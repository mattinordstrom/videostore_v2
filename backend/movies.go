package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	rentalPeriod = 3 * 24 * time.Hour
	maxCopies    = 1000
)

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
	ID           bson.ObjectID `bson:"_id,omitempty" json:"-"`
	CustomerID   bson.ObjectID `bson:"customerId" json:"customerId"`
	CustomerName string        `bson:"customerName" json:"customerName"`
	RentedAt     time.Time     `bson:"rentedAt" json:"rentedAt"`
	DueAt        time.Time     `bson:"dueAt" json:"dueAt"`
}

func createMovieIndexes(ctx context.Context, movies *mongo.Collection) error {
	_, err := movies.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "title", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	return err
}

func registerMovieRoutes(mux *http.ServeMux, movies, customers, rentals *mongo.Collection) {
	mux.HandleFunc("GET /api/movies", func(w http.ResponseWriter, r *http.Request) {
		result := []Movie{}
		if err := findAll(r, movies, &result); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, result)
	})

	mux.HandleFunc("POST /api/movies/{id}/rent", func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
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
		err = customers.FindOne(r.Context(), bson.M{"_id": customerID, "deactivatedAt": nil}).Decode(&customer)
		if errors.Is(err, mongo.ErrNoDocuments) {
			http.Error(w, "customer not found or deactivated", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		now := time.Now().UTC()
		rental := Rental{
			ID:           bson.NewObjectID(),
			CustomerID:   customer.ID,
			CustomerName: customer.Name,
			RentedAt:     now,
			DueAt:        now.Add(rentalPeriod),
		}
		// "copies.$" is the first copy matched by the filter, i.e. a free one.
		movie, ok := updateMovie(w, r, movies, id,
			bson.M{"copies.rental": nil},
			bson.M{"$set": bson.M{"copies.$.rental": rental}},
			"no copies available", options.After)
		if !ok {
			return
		}
		// The copy is rented either way, so a failed history write is logged rather than reported as a failed rent.
		if err := recordRental(r.Context(), rentals, movie, rental); err != nil {
			log.Printf("record rental %s: %v", rental.ID.Hex(), err)
		}

		// Checked again after the write: a deactivation or rename may have run since the customer was read.
		var current Customer
		err = customers.FindOne(r.Context(), bson.M{"_id": customer.ID}).Decode(&current)
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err != nil || current.DeactivatedAt != nil {
			if err := undoRental(r.Context(), movies, rentals, movie.ID, rental.ID); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			http.Error(w, "customer not found or deactivated", http.StatusBadRequest)
			return
		}
		if current.Name != rental.CustomerName {
			if err := syncCustomerName(r.Context(), customers, movies, rentals, customer.ID); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if err := movies.FindOne(r.Context(), bson.M{"_id": movie.ID}).Decode(&movie); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		writeJSON(w, movie)
	})

	mux.HandleFunc("POST /api/movies/{id}/copies/{copyId}/return", func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		copyID, ok := pathID(w, r, "copyId")
		if !ok {
			return
		}
		// The document from before the update holds the rental, which the history record is matched on.
		movie, ok := updateMovie(w, r, movies, id,
			bson.M{"copies": bson.M{"$elemMatch": bson.M{"_id": copyID, "rental": bson.M{"$ne": nil}}}},
			bson.M{"$set": bson.M{"copies.$.rental": nil}},
			"copy not rented", options.Before)
		if !ok {
			return
		}
		var returned *Rental
		for i, c := range movie.Copies {
			if c.ID == copyID {
				returned, movie.Copies[i].Rental = c.Rental, nil
			}
		}
		if err := recordReturn(r.Context(), rentals, movie, copyID, returned); err != nil {
			log.Printf("record return of copy %s: %v", copyID.Hex(), err)
		}
		writeJSON(w, movie)
	})

	mux.HandleFunc("POST /api/movies", func(w http.ResponseWriter, r *http.Request) {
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
		if body.Title == "" || body.Copies < 1 || body.Copies > maxCopies {
			http.Error(w, fmt.Sprintf("title and 1 to %d copies required", maxCopies), http.StatusBadRequest)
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

	mux.HandleFunc("DELETE /api/movies/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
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
			notFoundOrConflict(w, r, movies, id, "copies still rented")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("PUT /api/movies/{id}/copies", func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		var body struct {
			Count int `json:"count"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Count < 1 || body.Count > maxCopies {
			http.Error(w, fmt.Sprintf("count must be 1 to %d", maxCopies), http.StatusBadRequest)
			return
		}

		var movie Movie
		err := movies.FindOne(r.Context(), bson.M{"_id": id}).Decode(&movie)
		if errors.Is(err, mongo.ErrNoDocuments) {
			http.Error(w, "movie not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		diff := body.Count - len(movie.Copies)
		update := bson.M{"$push": bson.M{"copies": bson.M{"$each": newCopies(max(diff, 0))}}}
		if diff < 0 {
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
			update = bson.M{"$pull": bson.M{"copies": bson.M{"_id": bson.M{"$in": free[len(free)+diff:]}, "rental": nil}}}
		}
		// $size makes the update apply only to the copies it was worked out from, so overlapping saves don't add up.
		if movie, ok := updateMovie(w, r, movies, id, bson.M{"copies": bson.M{"$size": len(movie.Copies)}}, update,
			"copies changed meanwhile, try again", options.After); ok {
			writeJSON(w, movie)
		}
	})
}

func updateMovie(w http.ResponseWriter, r *http.Request, movies *mongo.Collection, id bson.ObjectID, filter, update bson.M, conflict string, doc options.ReturnDocument) (Movie, bool) {
	filter["_id"] = id
	var movie Movie
	err := movies.FindOneAndUpdate(r.Context(), filter, update,
		options.FindOneAndUpdate().SetReturnDocument(doc)).Decode(&movie)
	if errors.Is(err, mongo.ErrNoDocuments) {
		notFoundOrConflict(w, r, movies, id, conflict)
		return movie, false
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return movie, false
	}
	return movie, true
}

func notFoundOrConflict(w http.ResponseWriter, r *http.Request, movies *mongo.Collection, id bson.ObjectID, conflict string) {
	n, err := movies.CountDocuments(r.Context(), bson.M{"_id": id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if n == 0 {
		http.Error(w, "movie not found", http.StatusNotFound)
		return
	}
	http.Error(w, conflict, http.StatusConflict)
}

func newCopies(n int) []Copy {
	copies := make([]Copy, n)
	for i := range copies {
		copies[i] = Copy{ID: bson.NewObjectID()}
	}
	return copies
}
