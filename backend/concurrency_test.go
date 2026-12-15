package main

import (
	"fmt"
	"sync"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func (a *testAPI) parallel(n int, request func(i int) (method, path string, body any)) map[int]int {
	var mu sync.Mutex
	statuses := map[int]int{}
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			method, path, body := request(i)
			status, data, err := a.call(method, path, body)
			if err != nil {
				a.t.Error(err)
			}
			if status >= 500 {
				a.t.Errorf("%s %s: %d %s", method, path, status, data)
			}
			mu.Lock()
			statuses[status]++
			mu.Unlock()
		})
	}
	wg.Wait()
	return statuses
}

func (a *testAPI) movie(id bson.ObjectID) Movie {
	a.t.Helper()
	for _, m := range a.movies() {
		if m.ID == id {
			return m
		}
	}
	a.t.Fatalf("movie %v not found", id)
	return Movie{}
}

func (a *testAPI) customer(id bson.ObjectID) Customer {
	a.t.Helper()
	for _, c := range a.customers() {
		if c.ID == id {
			return c
		}
	}
	a.t.Fatalf("customer %v not found", id)
	return Customer{}
}

func TestParallelSetCopies(t *testing.T) {
	a := newTestAPI(t)
	m := a.createMovie("Robocop", 2)
	path := "/api/movies/" + m.ID.Hex() + "/copies"

	statuses := a.parallel(10, func(int) (string, string, any) { return "PUT", path, map[string]any{"count": 4} })
	if n := len(a.movie(m.ID).Copies); n != 4 || statuses[200] == 0 || statuses[200]+statuses[409] != 10 {
		t.Fatalf("parallel set to 4: %d copies, statuses %v", n, statuses)
	}

	a.parallel(10, func(i int) (string, string, any) { return "PUT", path, map[string]any{"count": 1 + 4*(i%2)} })
	if n := len(a.movie(m.ID).Copies); n != 1 && n != 5 {
		t.Fatalf("parallel set to 1 and 5 left %d copies", n)
	}
}

func TestParallelRename(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Marty")
	m := a.createMovie("Back to the Future", 1)
	a.rent(m, c)

	for round := range 20 {
		a.parallel(10, func(i int) (string, string, any) {
			return "PUT", "/api/customers/" + c.ID.Hex(), map[string]any{"name": fmt.Sprintf("Marty %d-%d", round, i)}
		})

		name := a.customer(c.ID).Name
		if got := a.movie(m.ID).Copies[0].Rental.CustomerName; got != name {
			t.Fatalf("round %d: rental says %q, customer is %q", round, got, name)
		}
		if got := a.history("customers", c.ID)[0].CustomerName; got != name {
			t.Fatalf("round %d: history says %q, customer is %q", round, got, name)
		}
	}
}

func TestRenameDuringRent(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Ripley")

	for round := range 20 {
		m := a.createMovie(fmt.Sprintf("Aliens %d", round), 4)
		a.parallel(8, func(i int) (string, string, any) {
			if i%2 == 0 {
				return "POST", "/api/movies/" + m.ID.Hex() + "/rent", map[string]any{"customerId": c.ID.Hex()}
			}
			return "PUT", "/api/customers/" + c.ID.Hex(), map[string]any{"name": fmt.Sprintf("Ripley %d-%d", round, i)}
		})

		name := a.customer(c.ID).Name
		rented := rentedBy(a.movie(m.ID), c.ID)
		if len(rented) != 4 {
			t.Fatalf("round %d: %d copies rented, want 4", round, len(rented))
		}
		for _, cp := range rented {
			if cp.Rental.CustomerName != name {
				t.Fatalf("round %d: rental says %q, customer is %q", round, cp.Rental.CustomerName, name)
			}
		}
		for _, rec := range a.history("customers", c.ID) {
			if rec.CustomerName != name {
				t.Fatalf("round %d: history says %q, customer is %q", round, rec.CustomerName, name)
			}
		}
	}
}

func TestDeactivateDuringRent(t *testing.T) {
	a := newTestAPI(t)
	for round := range 15 {
		c := a.createCustomer(fmt.Sprintf("Customer %d", round))
		m := a.createMovie(fmt.Sprintf("Movie %d", round), 5)

		a.parallel(4, func(i int) (string, string, any) {
			if i == 0 {
				return "POST", "/api/customers/" + c.ID.Hex() + "/deactivate", nil
			}
			return "POST", "/api/movies/" + m.ID.Hex() + "/rent", map[string]any{"customerId": c.ID.Hex()}
		})

		out := len(rentedBy(a.movie(m.ID), c.ID))
		open := 0
		for _, rec := range a.history("customers", c.ID) {
			if rec.ReturnedAt == nil {
				open++
			}
		}
		if open != out {
			t.Errorf("round %d: %d copies out but %d open history records", round, out, open)
		}
		if a.customer(c.ID).DeactivatedAt != nil && out > 0 {
			t.Errorf("round %d: deactivated customer has %d tapes out", round, out)
		}
	}
}

func TestReturnClosesItsOwnRecord(t *testing.T) {
	a := newTestAPI(t)
	marty := a.createCustomer("Marty")
	ferris := a.createCustomer("Ferris")
	m := a.rent(a.createMovie("Ghostbusters", 1), marty)

	// Like re-running the seed import: the copy is freed but Marty's record stays open.
	if _, err := a.db.Collection("movies").UpdateOne(t.Context(),
		bson.M{"_id": m.ID}, bson.M{"$set": bson.M{"copies.0.rental": nil}}); err != nil {
		t.Fatal(err)
	}
	m = a.rent(m, ferris)
	a.returnCopy(m, m.Copies[0], 200)

	if rec := a.history("customers", ferris.ID)[0]; rec.ReturnedAt == nil {
		t.Error("Ferris's record was not closed")
	}
	if rec := a.history("customers", marty.ID)[0]; rec.ReturnedAt != nil {
		t.Error("Marty's stale record was closed by Ferris's return")
	}
}

func TestReturnWritesMissingRecord(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Sarah")
	m := a.rent(a.createMovie("The Terminator", 1), c)
	if _, err := a.db.Collection("rentals").DeleteMany(t.Context(), bson.M{}); err != nil {
		t.Fatal(err)
	}

	a.returnCopy(m, m.Copies[0], 200)

	h := a.history("customers", c.ID)
	if len(h) != 1 || h[0].ReturnedAt == nil || h[0].MovieTitle != "The Terminator" ||
		h[0].CopyID != m.Copies[0].ID || !h[0].DueAt.Equal(m.Copies[0].Rental.DueAt) {
		t.Fatalf("history after return: %+v", h)
	}
}
