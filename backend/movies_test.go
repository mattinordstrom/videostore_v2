package main

import (
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCreateMovie(t *testing.T) {
	a := newTestAPI(t)
	m := a.createMovie("  Aliens  ", 3)
	if m.Title != "Aliens" || len(m.Copies) != 3 || rentedCount(m) != 0 {
		t.Fatalf("unexpected movie %+v", m)
	}

	tests := []struct {
		name string
		body any
		want int
	}{
		{"duplicate title", map[string]any{"title": "Aliens", "copies": 1}, 409},
		{"blank title", map[string]any{"title": "   ", "copies": 1}, 400},
		{"zero copies", map[string]any{"title": "Predator", "copies": 0}, 400},
		{"negative copies", map[string]any{"title": "Predator", "copies": -2}, 400},
		{"too many copies", map[string]any{"title": "Predator", "copies": maxCopies + 1}, 400},
		{"huge copies", map[string]any{"title": "Predator", "copies": 1e10}, 400},
		{"malformed json", "{", 400},
		{"wrong type", map[string]any{"title": 5, "copies": 1}, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a.in(t).expect("POST", "/api/movies", tt.body, tt.want)
		})
	}
	if n := len(a.movies()); n != 1 {
		t.Fatalf("got %d movies, want 1", n)
	}
}

func TestSetCopies(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Marty")
	m := a.createMovie("Back to the Future", 2)
	m = a.rent(m, c)
	rented := rentedBy(m, c.ID)[0]
	path := "/api/movies/" + m.ID.Hex() + "/copies"

	m = decode[Movie](t, a.expect("PUT", path, map[string]any{"count": 4}, 200))
	if len(m.Copies) != 4 || rentedCount(m) != 1 {
		t.Fatalf("after increase: %d copies, %d rented", len(m.Copies), rentedCount(m))
	}

	m = decode[Movie](t, a.expect("PUT", path, map[string]any{"count": 1}, 200))
	if len(m.Copies) != 1 || m.Copies[0].ID != rented.ID || m.Copies[0].Rental == nil {
		t.Fatalf("decrease should keep only the rented copy, got %+v", m.Copies)
	}

	a.expect("PUT", path, map[string]any{"count": 0}, 400)
	a.expect("PUT", path, map[string]any{"count": 2}, 200)
	a.rent(m, c)
	a.expect("PUT", path, map[string]any{"count": 1}, 409)
	if m := a.movies()[0]; len(m.Copies) != 2 || rentedCount(m) != 2 {
		t.Fatalf("rejected decrease changed the movie: %d copies, %d rented", len(m.Copies), rentedCount(m))
	}
}

func TestDeleteMovie(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Ripley")
	m := a.rent(a.createMovie("Alien", 1), c)
	path := "/api/movies/" + m.ID.Hex()

	a.expect("DELETE", path, nil, 409)
	a.returnCopy(m, m.Copies[0], 200)
	a.expect("DELETE", path, nil, 204)
	a.expect("DELETE", path, nil, 404)
	if n := len(a.movies()); n != 0 {
		t.Fatalf("got %d movies, want 0", n)
	}
}

func TestRent(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Ferris")
	m := a.createMovie("Top Gun", 1)

	before := time.Now().UTC().Truncate(time.Millisecond)
	m = a.rent(m, c)
	after := time.Now().UTC()

	r := m.Copies[0].Rental
	if r == nil {
		t.Fatal("copy not rented")
	}
	if r.CustomerID != c.ID || r.CustomerName != "Ferris" {
		t.Errorf("rental customer = %v %q, want %v Ferris", r.CustomerID, r.CustomerName, c.ID)
	}
	if r.RentedAt.Before(before) || r.RentedAt.After(after) {
		t.Errorf("rentedAt %v not between %v and %v", r.RentedAt, before, after)
	}
	if d := r.DueAt.Sub(r.RentedAt); d != rentalPeriod {
		t.Errorf("due after %v, want %v", d, rentalPeriod)
	}

	a.expect("POST", "/api/movies/"+m.ID.Hex()+"/rent", map[string]any{"customerId": c.ID.Hex()}, 409)
}

func TestRentRequiresActiveCustomer(t *testing.T) {
	a := newTestAPI(t)
	m := a.createMovie("Ghostbusters", 2)
	c := a.createCustomer("Sarah")
	a.expect("POST", "/api/customers/"+c.ID.Hex()+"/deactivate", nil, 200)
	path := "/api/movies/" + m.ID.Hex() + "/rent"

	a.expect("POST", path, map[string]any{"customerId": c.ID.Hex()}, 400)
	a.expect("POST", path, map[string]any{"customerId": bson.NewObjectID().Hex()}, 400)
	if n := rentedCount(a.movies()[0]); n != 0 {
		t.Fatalf("%d copies rented, want 0", n)
	}

	a.expect("POST", "/api/customers/"+c.ID.Hex()+"/reactivate", nil, 200)
	a.rent(m, c)
}

func TestReturn(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Marty")
	m := a.createMovie("Gremlins", 2)
	a.rent(m, c)
	m = a.rent(m, c)
	first, second := m.Copies[0], m.Copies[1]

	a.returnCopy(m, first, 200)
	m = a.movies()[0]
	if m.Copies[0].Rental != nil || m.Copies[1].Rental == nil || m.Copies[1].ID != second.ID {
		t.Fatalf("return should free only the first copy, got %+v", m.Copies)
	}
	a.returnCopy(m, first, 409)
	a.returnCopy(m, Copy{ID: bson.NewObjectID()}, 409)
}

func TestParallelRent(t *testing.T) {
	a := newTestAPI(t)
	const requests, copies = 20, 3
	c := a.createCustomer("Marty")
	m := a.createMovie("The Terminator", copies)
	path := "/api/movies/" + m.ID.Hex() + "/rent"

	var mu sync.Mutex
	statuses := map[int]int{}
	var wg sync.WaitGroup
	for range requests {
		wg.Go(func() {
			status, _, err := a.call("POST", path, map[string]any{"customerId": c.ID.Hex()})
			if err != nil {
				t.Error(err)
			}
			mu.Lock()
			statuses[status]++
			mu.Unlock()
		})
	}
	wg.Wait()

	if statuses[200] != copies || statuses[409] != requests-copies {
		t.Fatalf("statuses %v, want %d×200 and %d×409", statuses, copies, requests-copies)
	}
	if n := rentedCount(a.movies()[0]); n != copies {
		t.Fatalf("%d copies rented, want %d", n, copies)
	}
	h := a.history("movies", m.ID)
	seen := map[bson.ObjectID]bool{}
	for _, rec := range h {
		seen[rec.CopyID] = true
	}
	if len(h) != copies || len(seen) != copies {
		t.Fatalf("got %d history records for %d copies, want %d each", len(h), len(seen), copies)
	}
}

func TestInvalidMovieRequests(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Ripley")
	m := a.createMovie("Aliens", 1)
	unknown := bson.NewObjectID().Hex()
	valid := map[string]any{"customerId": c.ID.Hex()}

	tests := []struct {
		method, path string
		body         any
		want         int
	}{
		{"POST", "/api/movies/nope/rent", valid, 400},
		{"POST", "/api/movies/" + unknown + "/rent", valid, 404},
		{"POST", "/api/movies/" + m.ID.Hex() + "/rent", "not json", 400},
		{"POST", "/api/movies/" + m.ID.Hex() + "/rent", map[string]any{"customerId": "nope"}, 400},
		{"POST", "/api/movies/" + m.ID.Hex() + "/rent", map[string]any{}, 400},
		{"POST", "/api/movies/nope/copies/" + unknown + "/return", nil, 400},
		{"POST", "/api/movies/" + m.ID.Hex() + "/copies/nope/return", nil, 400},
		{"POST", "/api/movies/" + unknown + "/copies/" + unknown + "/return", nil, 404},
		{"DELETE", "/api/movies/nope", nil, 400},
		{"DELETE", "/api/movies/" + unknown, nil, 404},
		{"PUT", "/api/movies/nope/copies", map[string]any{"count": 2}, 400},
		{"PUT", "/api/movies/" + unknown + "/copies", map[string]any{"count": 2}, 404},
		{"PUT", "/api/movies/" + m.ID.Hex() + "/copies", map[string]any{"count": "2"}, 400},
		{"PUT", "/api/movies/" + m.ID.Hex() + "/copies", "", 400},
		{"PUT", "/api/movies/" + m.ID.Hex() + "/copies", map[string]any{"count": maxCopies + 1}, 400},
		{"PUT", "/api/movies/" + m.ID.Hex() + "/copies", map[string]any{"count": 1e10}, 400},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			a.in(t).expect(tt.method, tt.path, tt.body, tt.want)
		})
	}
}
