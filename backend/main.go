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

func main() {
	client, err := mongo.Connect(options.Client().ApplyURI(env("MONGO_URI", "mongodb://localhost:27017")))
	if err != nil {
		log.Fatal(err)
	}
	handler, err := newServer(context.Background(), client.Database(env("MONGO_DB", "videostore")))
	if err != nil {
		log.Fatal(err)
	}
	addr := ":" + env("PORT", "8080")
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}

func newServer(ctx context.Context, db *mongo.Database) (http.Handler, error) {
	movies := db.Collection("movies")
	customers := db.Collection("customers")
	rentals := db.Collection("rentals")
	if err := createMovieIndexes(ctx, movies); err != nil {
		return nil, err
	}
	if err := createCustomerIndexes(ctx, customers); err != nil {
		return nil, err
	}
	if err := createRentalIndexes(ctx, rentals); err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	registerMovieRoutes(mux, movies, customers, rentals)
	registerCustomerRoutes(mux, customers, movies, rentals)
	registerRentalRoutes(mux, rentals)
	return mux, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func findAll(r *http.Request, coll *mongo.Collection, result any) error {
	cur, err := coll.Find(r.Context(), bson.M{})
	if err != nil {
		return err
	}
	return cur.All(r.Context(), result)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func pathID(w http.ResponseWriter, r *http.Request, name string) (bson.ObjectID, bool) {
	id, err := bson.ObjectIDFromHex(r.PathValue(name))
	if err != nil {
		http.Error(w, "invalid "+name, http.StatusBadRequest)
		return id, false
	}
	return id, true
}
