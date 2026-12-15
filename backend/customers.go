package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const firstMemberNumber = 1001

type Customer struct {
	ID            bson.ObjectID `bson:"_id,omitempty" json:"id"`
	MemberNumber  int           `bson:"memberNumber" json:"memberNumber"`
	Name          string        `bson:"name" json:"name"`
	Email         string        `bson:"email" json:"email"`
	Phone         string        `bson:"phone" json:"phone"`
	DeactivatedAt *time.Time    `bson:"deactivatedAt,omitempty" json:"deactivatedAt"`
}

type customerInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func (in *customerInput) decode(r *http.Request) error {
	if err := json.NewDecoder(r.Body).Decode(in); err != nil {
		return errors.New("invalid body")
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(in.Email)
	in.Phone = strings.TrimSpace(in.Phone)
	if in.Name == "" {
		return errors.New("name is required")
	}
	return nil
}

func createCustomerIndexes(ctx context.Context, customers *mongo.Collection) error {
	// Partial so customers created before member numbers existed don't collide on a missing value.
	_, err := customers.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "memberNumber", Value: 1}},
		Options: options.Index().SetUnique(true).
			SetPartialFilterExpression(bson.M{"memberNumber": bson.M{"$type": "number"}}),
	})
	return err
}

func registerCustomerRoutes(mux *http.ServeMux, customers, movies, rentals *mongo.Collection) {
	mux.HandleFunc("GET /api/customers", func(w http.ResponseWriter, r *http.Request) {
		result := []Customer{}
		if err := findAll(r, customers, &result); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, result)
	})

	mux.HandleFunc("POST /api/customers", func(w http.ResponseWriter, r *http.Request) {
		var in customerInput
		if err := in.decode(r); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// Retry in case a customer with that number was inserted outside the API, e.g. by mongoimport.
		for range 3 {
			number, err := nextMemberNumber(r.Context(), customers)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			customer := Customer{
				ID:           bson.NewObjectID(),
				MemberNumber: number,
				Name:         in.Name,
				Email:        in.Email,
				Phone:        in.Phone,
			}
			_, err = customers.InsertOne(r.Context(), customer)
			if mongo.IsDuplicateKeyError(err) {
				continue
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, customer)
			return
		}
		http.Error(w, "could not assign a member number, try again", http.StatusConflict)
	})

	mux.HandleFunc("PUT /api/customers/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		var in customerInput
		if err := in.decode(r); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		customer, ok := updateCustomer(w, r, customers, id,
			bson.M{"$set": bson.M{"name": in.Name, "email": in.Email, "phone": in.Phone}})
		if !ok {
			return
		}
		if err := syncCustomerName(r.Context(), customers, movies, rentals, id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, customer)
	})

	mux.HandleFunc("POST /api/customers/{id}/deactivate", func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		// Deactivate first and check for tapes after; rent checks the customer after its write, so one of them sees the other.
		customer, ok := updateCustomer(w, r, customers, id,
			bson.M{"$set": bson.M{"deactivatedAt": time.Now().UTC()}})
		if !ok {
			return
		}
		out, err := movies.CountDocuments(r.Context(), bson.M{"copies.rental.customerId": id})
		if err == nil && out == 0 {
			writeJSON(w, customer)
			return
		}
		if _, undoErr := customers.UpdateOne(r.Context(),
			bson.M{"_id": id, "deactivatedAt": *customer.DeactivatedAt},
			bson.M{"$unset": bson.M{"deactivatedAt": ""}}); undoErr != nil && err == nil {
			err = undoErr
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Error(w, "customer still has tapes out", http.StatusConflict)
	})

	mux.HandleFunc("POST /api/customers/{id}/reactivate", func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		if customer, ok := updateCustomer(w, r, customers, id,
			bson.M{"$unset": bson.M{"deactivatedAt": ""}}); ok {
			writeJSON(w, customer)
		}
	})
}

func updateCustomer(w http.ResponseWriter, r *http.Request, customers *mongo.Collection, id bson.ObjectID, update bson.M) (Customer, bool) {
	var customer Customer
	err := customers.FindOneAndUpdate(r.Context(), bson.M{"_id": id}, update,
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&customer)
	if errors.Is(err, mongo.ErrNoDocuments) {
		http.Error(w, "customer not found", http.StatusNotFound)
		return customer, false
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return customer, false
	}
	return customer, true
}

func nextMemberNumber(ctx context.Context, customers *mongo.Collection) (int, error) {
	var last Customer
	err := customers.FindOne(ctx,
		bson.M{"memberNumber": bson.M{"$type": "number"}},
		options.FindOne().SetSort(bson.D{{Key: "memberNumber", Value: -1}})).Decode(&last)
	if errors.Is(err, mongo.ErrNoDocuments) {
		last.MemberNumber = firstMemberNumber - 1
	} else if err != nil {
		return 0, err
	}

	counters := customers.Database().Collection("counters")
	filter := bson.M{"_id": "memberNumber"}
	// $max lets the counter catch up with customers imported outside the API.
	_, err = counters.UpdateOne(ctx, filter, bson.M{"$max": bson.M{"seq": last.MemberNumber}},
		options.UpdateOne().SetUpsert(true))
	if err != nil {
		return 0, err
	}
	var counter struct {
		Seq int `bson:"seq"`
	}
	err = counters.FindOneAndUpdate(ctx, filter, bson.M{"$inc": bson.M{"seq": 1}},
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&counter)
	return counter.Seq, err
}

// Rentals and history keep a copy of the name; repeat until no rename ran in between.
func syncCustomerName(ctx context.Context, customers, movies, rentals *mongo.Collection, id bson.ObjectID) error {
	for range 5 {
		var before Customer
		if err := customers.FindOne(ctx, bson.M{"_id": id}).Decode(&before); err != nil {
			return err
		}
		_, err := movies.UpdateMany(ctx,
			bson.M{"copies": bson.M{"$elemMatch": bson.M{"rental.customerId": id, "rental.customerName": bson.M{"$ne": before.Name}}}},
			bson.M{"$set": bson.M{"copies.$[c].rental.customerName": before.Name}},
			options.UpdateMany().SetArrayFilters([]any{bson.M{"c.rental.customerId": id}}))
		if err != nil {
			return err
		}
		_, err = rentals.UpdateMany(ctx,
			bson.M{"customerId": id, "customerName": bson.M{"$ne": before.Name}},
			bson.M{"$set": bson.M{"customerName": before.Name}})
		if err != nil {
			return err
		}
		var after Customer
		if err := customers.FindOne(ctx, bson.M{"_id": id}).Decode(&after); err != nil {
			return err
		}
		if after.Name == before.Name {
			return nil
		}
	}
	return errors.New("customer was renamed too often at once, try again")
}
