package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const rentalPeriod = 3 * 24 * time.Hour

type Tape struct {
	ID       bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Title    string        `bson:"title" json:"title"`
	Year     int           `bson:"year" json:"year"`
	Category string        `bson:"category" json:"category"`
	Rental   *Rental       `bson:"rental" json:"rental"`
}

type Rental struct {
	CustomerID   bson.ObjectID `bson:"customerId" json:"customerId"`
	CustomerName string        `bson:"customerName" json:"customerName"`
	RentedAt     time.Time     `bson:"rentedAt" json:"rentedAt"`
	DueAt        time.Time     `bson:"dueAt" json:"dueAt"`
}

type Customer struct {
	ID    bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name  string        `bson:"name" json:"name"`
	Email string        `bson:"email" json:"email"`
}

func main() {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal(err)
	}
	db := client.Database("videostore")
	tapes := db.Collection("tapes")
	customers := db.Collection("customers")

	_, err = tapes.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys:    bson.D{{Key: "title", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("GET /api/tapes", func(w http.ResponseWriter, r *http.Request) {
		result := []Tape{}
		if err := findAll(r, tapes, &result); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, result)
	})

	http.HandleFunc("GET /api/customers", func(w http.ResponseWriter, r *http.Request) {
		result := []Customer{}
		if err := findAll(r, customers, &result); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, result)
	})

	http.HandleFunc("POST /api/tapes/{id}/rent", func(w http.ResponseWriter, r *http.Request) {
		id, err := bson.ObjectIDFromHex(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		var body struct {
			CustomerID string `json:"customerId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		customerID, err := bson.ObjectIDFromHex(body.CustomerID)
		if err != nil {
			http.Error(w, "invalid customerId", http.StatusBadRequest)
			return
		}

		// Mongo has no foreign keys, so the customer reference is checked here.
		var customer Customer
		err = customers.FindOne(r.Context(), bson.M{"_id": customerID}).Decode(&customer)
		if errors.Is(err, mongo.ErrNoDocuments) {
			http.Error(w, "customer not found", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		now := time.Now().UTC()
		rental := Rental{
			CustomerID:   customer.ID,
			CustomerName: customer.Name,
			RentedAt:     now,
			DueAt:        now.Add(rentalPeriod),
		}
		updateTape(w, r, tapes,
			bson.M{"_id": id, "rental": nil},
			bson.M{"$set": bson.M{"rental": rental}},
			"tape not available")
	})

	http.HandleFunc("POST /api/tapes/{id}/return", func(w http.ResponseWriter, r *http.Request) {
		id, err := bson.ObjectIDFromHex(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		updateTape(w, r, tapes,
			bson.M{"_id": id, "rental": bson.M{"$ne": nil}},
			bson.M{"$set": bson.M{"rental": nil}},
			"tape not rented")
	})

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func findAll(r *http.Request, coll *mongo.Collection, result any) error {
	cur, err := coll.Find(r.Context(), bson.M{})
	if err != nil {
		return err
	}
	return cur.All(r.Context(), result)
}

func updateTape(w http.ResponseWriter, r *http.Request, tapes *mongo.Collection, filter, update bson.M, conflict string) {
	var tape Tape
	err := tapes.FindOneAndUpdate(r.Context(), filter, update,
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&tape)
	if errors.Is(err, mongo.ErrNoDocuments) {
		http.Error(w, conflict, http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, tape)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
