package main

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func (a *testAPI) history(kind string, id bson.ObjectID) []RentalRecord {
	a.t.Helper()
	return decode[[]RentalRecord](a.t, a.expect("GET", "/api/"+kind+"/"+id.Hex()+"/rentals", nil, 200))
}

func TestRentalHistory(t *testing.T) {
	a := newTestAPI(t)
	marty := a.createCustomer("Marty")
	ripley := a.createCustomer("Ripley")
	m := a.createMovie("Back to the Future", 2)

	m = a.rent(m, marty)
	rented := rentedBy(m, marty.ID)[0]
	h := a.history("customers", marty.ID)
	if len(h) != 1 {
		t.Fatalf("got %d records, want 1", len(h))
	}
	rec := h[0]
	if rec.MovieID != m.ID || rec.CopyID != rented.ID || rec.MovieTitle != "Back to the Future" ||
		rec.CustomerName != "Marty" || !rec.RentedAt.Equal(rented.Rental.RentedAt) ||
		!rec.DueAt.Equal(rented.Rental.DueAt) || rec.ReturnedAt != nil {
		t.Fatalf("unexpected open record %+v", rec)
	}

	before := time.Now().UTC().Truncate(time.Millisecond)
	a.returnCopy(m, rented, 200)
	after := time.Now().UTC()
	rec = a.history("customers", marty.ID)[0]
	if rec.ReturnedAt == nil || rec.ReturnedAt.Before(before) || rec.ReturnedAt.After(after) {
		t.Fatalf("returnedAt = %v, want between %v and %v", rec.ReturnedAt, before, after)
	}

	time.Sleep(2 * time.Millisecond)
	a.rent(m, marty)
	time.Sleep(2 * time.Millisecond)
	a.rent(m, ripley)

	h = a.history("customers", marty.ID)
	if len(h) != 2 || h[0].ReturnedAt != nil || h[1].ReturnedAt == nil {
		t.Fatalf("customer history should be newest first, got %+v", h)
	}
	h = a.history("movies", m.ID)
	if len(h) != 3 || h[0].CustomerID != ripley.ID || h[1].CustomerID != marty.ID || h[2].ReturnedAt == nil {
		t.Fatalf("movie history should be newest first, got %+v", h)
	}
	if h := a.history("customers", bson.NewObjectID()); len(h) != 0 {
		t.Fatalf("unknown customer has history %+v", h)
	}
}

func TestRentalHistoryOutlivesMovie(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Ripley")
	m := a.rent(a.createMovie("Alien", 1), c)
	a.returnCopy(m, m.Copies[0], 200)
	a.expect("DELETE", "/api/movies/"+m.ID.Hex(), nil, 204)

	h := a.history("customers", c.ID)
	if len(h) != 1 || h[0].MovieTitle != "Alien" || h[0].ReturnedAt == nil {
		t.Fatalf("history after delete: %+v", h)
	}
	if h := a.history("movies", m.ID); len(h) != 1 {
		t.Fatalf("movie history after delete: %+v", h)
	}
}

func TestRenameUpdatesHistory(t *testing.T) {
	a := newTestAPI(t)
	marty := a.createCustomer("Marty")
	ripley := a.createCustomer("Ripley")
	m := a.createMovie("Aliens", 3)
	m = a.rent(m, marty)
	a.returnCopy(m, rentedBy(m, marty.ID)[0], 200)
	a.rent(m, marty)
	a.rent(m, ripley)

	a.expect("PUT", "/api/customers/"+marty.ID.Hex(), map[string]any{"name": "Marty McFly"}, 200)

	for _, rec := range a.history("movies", m.ID) {
		want := "Marty McFly"
		if rec.CustomerID == ripley.ID {
			want = "Ripley"
		}
		if rec.CustomerName != want {
			t.Errorf("record for %v has name %q, want %q", rec.CustomerID, rec.CustomerName, want)
		}
	}
}

func TestReturnRentalWithoutHistory(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Ferris")
	copyID := bson.NewObjectID()
	m := Movie{ID: bson.NewObjectID(), Title: "Ferris Bueller's Day Off", Copies: []Copy{{
		ID:     copyID,
		Rental: &Rental{CustomerID: c.ID, CustomerName: "Ferris", RentedAt: time.Now(), DueAt: time.Now()},
	}}}
	if _, err := a.db.Collection("movies").InsertOne(t.Context(), m); err != nil {
		t.Fatal(err)
	}

	a.returnCopy(m, m.Copies[0], 200)
	if h := a.history("customers", c.ID); len(h) != 0 {
		t.Fatalf("return created history %+v", h)
	}
	a.rent(m, c)
	if h := a.history("customers", c.ID); len(h) != 1 || h[0].CopyID != copyID {
		t.Fatalf("history after renting again: %+v", h)
	}
}

func TestInvalidHistoryRequests(t *testing.T) {
	a := newTestAPI(t)
	a.expect("GET", "/api/customers/nope/rentals", nil, 400)
	a.expect("GET", "/api/movies/nope/rentals", nil, 400)
}
