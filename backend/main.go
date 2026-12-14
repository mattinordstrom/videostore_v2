package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Tape struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Title     string        `bson:"title" json:"title"`
	Year      int           `bson:"year" json:"year"`
	Available bool          `bson:"available" json:"available"`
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
	tapes := client.Database("videostore").Collection("tapes")
	seed(tapes)

	http.HandleFunc("GET /api/tapes", func(w http.ResponseWriter, r *http.Request) {
		cur, err := tapes.Find(r.Context(), bson.M{})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		result := []Tape{}
		if err := cur.All(r.Context(), &result); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})

	http.HandleFunc("POST /api/tapes/{id}/rent", func(w http.ResponseWriter, r *http.Request) {
		id, err := bson.ObjectIDFromHex(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		res, err := tapes.UpdateOne(r.Context(),
			bson.M{"_id": id, "available": true},
			bson.M{"$set": bson.M{"available": false}})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if res.MatchedCount == 0 {
			http.Error(w, "tape not available", http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func seed(tapes *mongo.Collection) {
	ctx := context.Background()
	n, err := tapes.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Fatal(err)
	}
	if n > 0 {
		return
	}
	_, err = tapes.InsertMany(ctx, []Tape{
		{Title: "Back to the Future", Year: 1985, Available: true},
		{Title: "Ghostbusters", Year: 1984, Available: true},
		{Title: "The Terminator", Year: 1984, Available: false},
		{Title: "Die Hard", Year: 1988, Available: true},
		{Title: "Jurassic Park", Year: 1993, Available: false},
	})
	if err != nil {
		log.Fatal(err)
	}
}
