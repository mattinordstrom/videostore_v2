package main

import (
	"encoding/json"
	"sync"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestCreateCustomer(t *testing.T) {
	a := newTestAPI(t)
	for i, name := range []string{"Marty", "Ripley", "Ferris"} {
		c := a.createCustomer(name)
		if want := firstMemberNumber + i; c.MemberNumber != want {
			t.Errorf("%s got member number %d, want %d", name, c.MemberNumber, want)
		}
	}

	c := decode[Customer](t, a.expect("POST", "/api/customers",
		map[string]any{"name": "  Sarah Connor ", "email": " sarah@example.com ", "phone": " 555-0184 "}, 200))
	if c.Name != "Sarah Connor" || c.Email != "sarah@example.com" || c.Phone != "555-0184" {
		t.Errorf("fields not trimmed: %+v", c)
	}

	a.expect("POST", "/api/customers", map[string]any{"name": "   "}, 400)
	a.expect("POST", "/api/customers", map[string]any{"email": "x@example.com"}, 400)
	if n := len(a.customers()); n != 4 {
		t.Fatalf("got %d customers, want 4", n)
	}
}

func TestParallelCreateCustomer(t *testing.T) {
	a := newTestAPI(t)
	const requests = 10

	var mu sync.Mutex
	var created []Customer
	var wg sync.WaitGroup
	for range requests {
		wg.Go(func() {
			status, data, err := a.call("POST", "/api/customers", map[string]any{"name": "Clone"})
			if err != nil || status != 200 {
				t.Errorf("create: status %d, err %v, body %s", status, err, data)
				return
			}
			var c Customer
			if err := json.Unmarshal(data, &c); err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			created = append(created, c)
			mu.Unlock()
		})
	}
	wg.Wait()

	seen := map[int]bool{}
	for _, c := range created {
		if seen[c.MemberNumber] {
			t.Errorf("member number %d given twice", c.MemberNumber)
		}
		seen[c.MemberNumber] = true
	}
}

func TestUpdateCustomer(t *testing.T) {
	a := newTestAPI(t)
	marty := a.createCustomer("Marty")
	ripley := a.createCustomer("Ripley")
	m := a.createMovie("Back to the Future", 3)
	a.rent(m, marty)
	a.rent(m, ripley)

	c := decode[Customer](t, a.expect("PUT", "/api/customers/"+marty.ID.Hex(),
		map[string]any{"name": " Marty McFly ", "phone": "555-0185"}, 200))
	if c.Name != "Marty McFly" || c.Phone != "555-0185" || c.MemberNumber != marty.MemberNumber {
		t.Fatalf("unexpected customer %+v", c)
	}

	m = a.movies()[0]
	if got := rentedBy(m, marty.ID)[0].Rental.CustomerName; got != "Marty McFly" {
		t.Errorf("Marty's rental name = %q", got)
	}
	if got := rentedBy(m, ripley.ID)[0].Rental.CustomerName; got != "Ripley" {
		t.Errorf("Ripley's rental name = %q", got)
	}
}

func TestDeactivateCustomer(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Ferris")
	m := a.rent(a.createMovie("Ferris Bueller's Day Off", 1), c)
	path := "/api/customers/" + c.ID.Hex()

	a.expect("POST", path+"/deactivate", nil, 409)
	a.returnCopy(m, m.Copies[0], 200)

	c = decode[Customer](t, a.expect("POST", path+"/deactivate", nil, 200))
	if c.DeactivatedAt == nil {
		t.Fatal("deactivatedAt not set")
	}
	if list := a.customers(); len(list) != 1 || list[0].DeactivatedAt == nil {
		t.Fatalf("deactivated customer should still be listed, got %+v", list)
	}

	c = decode[Customer](t, a.expect("POST", path+"/reactivate", nil, 200))
	if c.DeactivatedAt != nil {
		t.Fatal("deactivatedAt not cleared")
	}
}

func TestMemberNumberIndex(t *testing.T) {
	a := newTestAPI(t)
	customers := a.db.Collection("customers")
	ctx := t.Context()

	for range 2 {
		if _, err := customers.InsertOne(ctx, bson.M{"name": "No number"}); err != nil {
			t.Fatalf("customers without member number collided: %v", err)
		}
	}
	if _, err := customers.InsertOne(ctx, bson.M{"name": "A", "memberNumber": 5000}); err != nil {
		t.Fatal(err)
	}
	_, err := customers.InsertOne(ctx, bson.M{"name": "B", "memberNumber": 5000})
	if !mongo.IsDuplicateKeyError(err) {
		t.Fatalf("duplicate member number: got %v, want duplicate key error", err)
	}

	if c := a.createCustomer("Next"); c.MemberNumber != 5001 {
		t.Errorf("next member number = %d, want 5001", c.MemberNumber)
	}
}

func TestInvalidCustomerRequests(t *testing.T) {
	a := newTestAPI(t)
	c := a.createCustomer("Sarah")
	unknown := bson.NewObjectID().Hex()

	tests := []struct {
		method, path string
		body         any
		want         int
	}{
		{"POST", "/api/customers", "[", 400},
		{"POST", "/api/customers", map[string]any{"name": 42}, 400},
		{"PUT", "/api/customers/nope", map[string]any{"name": "X"}, 400},
		{"PUT", "/api/customers/" + unknown, map[string]any{"name": "X"}, 404},
		{"PUT", "/api/customers/" + c.ID.Hex(), "{", 400},
		{"PUT", "/api/customers/" + c.ID.Hex(), map[string]any{"name": " "}, 400},
		{"POST", "/api/customers/nope/deactivate", nil, 400},
		{"POST", "/api/customers/" + unknown + "/deactivate", nil, 404},
		{"POST", "/api/customers/nope/reactivate", nil, 400},
		{"POST", "/api/customers/" + unknown + "/reactivate", nil, 404},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			a.in(t).expect(tt.method, tt.path, tt.body, tt.want)
		})
	}
	if got := a.customers()[0]; got.Name != "Sarah" {
		t.Fatalf("rejected update changed the customer: %+v", got)
	}
}
