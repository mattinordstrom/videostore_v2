package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const rentalPeriod = 3 * 24 * time.Hour

type Movie struct {
	ID       bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Title    string        `bson:"title" json:"title"`
	Year     int           `bson:"year" json:"year"`
	Category string        `bson:"category" json:"category"`
	Copies   []Copy        `bson:"copies" json:"copies"`
}

type Copy struct {
	ID     bson.ObjectID `bson:"_id" json:"id"`
	Rental *Rental       `bson:"rental" json:"rental"`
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
	movies := db.Collection("movies")
	customers := db.Collection("customers")

	_, err = movies.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys:    bson.D{{Key: "title", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("GET /api/movies", func(w http.ResponseWriter, r *http.Request) {
		result := []Movie{}
		if err := findAll(r, movies, &result); err != nil {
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

	http.HandleFunc("POST /api/movies/{id}/rent", func(w http.ResponseWriter, r *http.Request) {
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
		// "copies.$" is the first copy matched by the filter, i.e. a free one.
		updateMovie(w, r, movies,
			bson.M{"_id": id, "copies.rental": nil},
			bson.M{"$set": bson.M{"copies.$.rental": rental}},
			"no copies available")
	})

	http.HandleFunc("POST /api/movies/{id}/copies/{copyId}/return", func(w http.ResponseWriter, r *http.Request) {
		id, err := bson.ObjectIDFromHex(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		copyID, err := bson.ObjectIDFromHex(r.PathValue("copyId"))
		if err != nil {
			http.Error(w, "invalid copyId", http.StatusBadRequest)
			return
		}
		updateMovie(w, r, movies,
			bson.M{"_id": id, "copies": bson.M{"$elemMatch": bson.M{"_id": copyID, "rental": bson.M{"$ne": nil}}}},
			bson.M{"$set": bson.M{"copies.$.rental": nil}},
			"copy not rented")
	})

	http.HandleFunc("POST /api/movies", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Title    string `json:"title"`
			Year     int    `json:"year"`
			Category string `json:"category"`
			Copies   int    `json:"copies"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		body.Title = strings.TrimSpace(body.Title)
		if body.Title == "" || body.Copies < 1 {
			http.Error(w, "title and at least one copy required", http.StatusBadRequest)
			return
		}
		movie := Movie{
			ID:       bson.NewObjectID(),
			Title:    body.Title,
			Year:     body.Year,
			Category: body.Category,
			Copies:   newCopies(body.Copies),
		}
		_, err := movies.InsertOne(r.Context(), movie)
		if mongo.IsDuplicateKeyError(err) {
			http.Error(w, "a movie with that title already exists", http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, movie)
	})

	http.HandleFunc("DELETE /api/movies/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := bson.ObjectIDFromHex(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		res, err := movies.DeleteOne(r.Context(), bson.M{
			"_id":    id,
			"copies": bson.M{"$not": bson.M{"$elemMatch": bson.M{"rental": bson.M{"$ne": nil}}}},
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if res.DeletedCount == 0 {
			n, err := movies.CountDocuments(r.Context(), bson.M{"_id": id})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if n == 0 {
				http.Error(w, "movie not found", http.StatusNotFound)
				return
			}
			http.Error(w, "copies still rented", http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	http.HandleFunc("PUT /api/movies/{id}/copies", func(w http.ResponseWriter, r *http.Request) {
		id, err := bson.ObjectIDFromHex(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		var body struct {
			Count int `json:"count"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Count < 1 {
			http.Error(w, "count must be at least 1", http.StatusBadRequest)
			return
		}

		var movie Movie
		err = movies.FindOne(r.Context(), bson.M{"_id": id}).Decode(&movie)
		if errors.Is(err, mongo.ErrNoDocuments) {
			http.Error(w, "movie not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		diff := body.Count - len(movie.Copies)
		if diff >= 0 {
			updateMovie(w, r, movies,
				bson.M{"_id": id},
				bson.M{"$push": bson.M{"copies": bson.M{"$each": newCopies(diff)}}},
				"movie not found")
			return
		}

		var free []bson.ObjectID
		for _, c := range movie.Copies {
			if c.Rental == nil {
				free = append(free, c.ID)
			}
		}
		if len(free) < -diff {
			http.Error(w, "can't remove rented copies", http.StatusConflict)
			return
		}
		// rental: null in the pull condition keeps a copy rented since the read.
		updateMovie(w, r, movies,
			bson.M{"_id": id},
			bson.M{"$pull": bson.M{"copies": bson.M{"_id": bson.M{"$in": free[len(free)+diff:]}, "rental": nil}}},
			"movie not found")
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

func updateMovie(w http.ResponseWriter, r *http.Request, movies *mongo.Collection, filter, update bson.M, conflict string) {
	var movie Movie
	err := movies.FindOneAndUpdate(r.Context(), filter, update,
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&movie)
	if errors.Is(err, mongo.ErrNoDocuments) {
		http.Error(w, conflict, http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, movie)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func newCopies(n int) []Copy {
	copies := make([]Copy, n)
	for i := range copies {
		copies[i] = Copy{ID: bson.NewObjectID()}
	}
	return copies
}
