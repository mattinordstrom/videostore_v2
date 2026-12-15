package main

import (
	"context"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type RentalRecord struct {
	ID           bson.ObjectID `bson:"_id" json:"id"`
	MovieID      bson.ObjectID `bson:"movieId" json:"movieId"`
	CopyID       bson.ObjectID `bson:"copyId" json:"copyId"`
	CustomerID   bson.ObjectID `bson:"customerId" json:"customerId"`
	CustomerName string        `bson:"customerName" json:"customerName"`
	MovieTitle   string        `bson:"movieTitle" json:"movieTitle"`
	RentedAt     time.Time     `bson:"rentedAt" json:"rentedAt"`
	DueAt        time.Time     `bson:"dueAt" json:"dueAt"`
	ReturnedAt   *time.Time    `bson:"returnedAt" json:"returnedAt"`
}

func createRentalIndexes(ctx context.Context, rentals *mongo.Collection) error {
	_, err := rentals.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "customerId", Value: 1}, {Key: "rentedAt", Value: -1}}},
		{Keys: bson.D{{Key: "movieId", Value: 1}, {Key: "rentedAt", Value: -1}}},
		{Keys: bson.D{{Key: "copyId", Value: 1}, {Key: "returnedAt", Value: 1}}},
	})
	return err
}

func registerRentalRoutes(mux *http.ServeMux, rentals *mongo.Collection) {
	history := func(field string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id, ok := pathID(w, r, "id")
			if !ok {
				return
			}
			cur, err := rentals.Find(r.Context(), bson.M{field: id},
				options.Find().SetSort(bson.D{{Key: "rentedAt", Value: -1}, {Key: "_id", Value: -1}}))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			result := []RentalRecord{}
			if err := cur.All(r.Context(), &result); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, result)
		}
	}
	mux.HandleFunc("GET /api/customers/{id}/rentals", history("customerId"))
	mux.HandleFunc("GET /api/movies/{id}/rentals", history("movieId"))
}

func recordRental(ctx context.Context, rentals *mongo.Collection, movie Movie, rental Rental) error {
	for _, c := range movie.Copies {
		if c.Rental != nil && c.Rental.ID == rental.ID {
			_, err := rentals.InsertOne(ctx, RentalRecord{
				ID:           rental.ID,
				MovieID:      movie.ID,
				CopyID:       c.ID,
				CustomerID:   rental.CustomerID,
				CustomerName: rental.CustomerName,
				MovieTitle:   movie.Title,
				RentedAt:     rental.RentedAt,
				DueAt:        rental.DueAt,
			})
			// A quick return may already have written the record.
			if mongo.IsDuplicateKeyError(err) {
				return nil
			}
			return err
		}
	}
	return nil
}

func undoRental(ctx context.Context, movies, rentals *mongo.Collection, movieID, rentalID bson.ObjectID) error {
	res, err := movies.UpdateOne(ctx,
		bson.M{"_id": movieID, "copies.rental._id": rentalID},
		bson.M{"$set": bson.M{"copies.$.rental": nil}})
	if err != nil || res.ModifiedCount == 0 {
		return err
	}
	_, err = rentals.DeleteOne(ctx, bson.M{"_id": rentalID})
	return err
}

func recordReturn(ctx context.Context, rentals *mongo.Collection, movie Movie, copyID bson.ObjectID, rental *Rental) error {
	// Rentals made before history existed have no id and no record.
	if rental == nil || rental.ID.IsZero() {
		return nil
	}
	// Upsert so a rental whose record was never written still ends up in the history.
	_, err := rentals.UpdateOne(ctx,
		bson.M{"_id": rental.ID},
		bson.M{
			"$set": bson.M{"returnedAt": time.Now().UTC()},
			"$setOnInsert": bson.M{
				"movieId":      movie.ID,
				"copyId":       copyID,
				"customerId":   rental.CustomerID,
				"customerName": rental.CustomerName,
				"movieTitle":   movie.Title,
				"rentedAt":     rental.RentedAt,
				"dueAt":        rental.DueAt,
			},
		},
		options.UpdateOne().SetUpsert(true))
	return err
}
