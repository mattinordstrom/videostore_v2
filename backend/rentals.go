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
			return err
		}
	}
	return nil
}

// Matched on the copy rather than the rental id, so rentals made before history existed can still be returned.
func recordReturn(ctx context.Context, rentals *mongo.Collection, copyID bson.ObjectID) error {
	_, err := rentals.UpdateOne(ctx,
		bson.M{"copyId": copyID, "returnedAt": nil},
		bson.M{"$set": bson.M{"returnedAt": time.Now().UTC()}})
	return err
}
