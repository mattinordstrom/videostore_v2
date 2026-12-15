package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	clientOnce sync.Once
	client     *mongo.Client
	clientErr  error

	// Each test database holds several open files in MongoDB, so only a few exist at once.
	databaseSlots = make(chan struct{}, 8)
)

func testClient(t *testing.T) *mongo.Client {
	t.Helper()
	clientOnce.Do(func() {
		uri := env("MONGO_URI", "mongodb://localhost:27017")
		client, clientErr = mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(2 * time.Second))
		if clientErr == nil {
			clientErr = client.Ping(context.Background(), nil)
		}
	})
	if clientErr != nil {
		t.Skipf("MongoDB not reachable (start it with `docker compose up -d`): %v", clientErr)
	}
	return client
}

type testAPI struct {
	t   *testing.T
	url string
	db  *mongo.Database
}

func newTestAPI(t *testing.T) *testAPI {
	t.Helper()
	t.Parallel()
	databaseSlots <- struct{}{}
	t.Cleanup(func() { <-databaseSlots })
	db := testClient(t).Database("videostore_test_" + bson.NewObjectID().Hex())
	t.Cleanup(func() { db.Drop(context.Background()) })
	handler, err := newServer(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &testAPI{t: t, url: srv.URL, db: db}
}

func (a *testAPI) in(t *testing.T) *testAPI {
	b := *a
	b.t = t
	return &b
}

// call is safe to use from goroutines, unlike expect.
func (a *testAPI) call(method, path string, body any) (int, []byte, error) {
	var r io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		r = bytes.NewBufferString(b)
	default:
		data, err := json.Marshal(b)
		if err != nil {
			return 0, nil, err
		}
		r = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, a.url+path, r)
	if err != nil {
		return 0, nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	return res.StatusCode, data, err
}

func (a *testAPI) expect(method, path string, body any, want int) []byte {
	a.t.Helper()
	status, data, err := a.call(method, path, body)
	if err != nil {
		a.t.Fatal(err)
	}
	if status != want {
		a.t.Fatalf("%s %s: got %d (%s), want %d", method, path, status, bytes.TrimSpace(data), want)
	}
	return data
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("decode %q: %v", data, err)
	}
	return v
}

func (a *testAPI) createMovie(title string, copies int) Movie {
	a.t.Helper()
	return decode[Movie](a.t, a.expect("POST", "/api/movies",
		map[string]any{"title": title, "year": 1985, "category": "Sci-Fi", "copies": copies}, 200))
}

func (a *testAPI) createCustomer(name string) Customer {
	a.t.Helper()
	return decode[Customer](a.t, a.expect("POST", "/api/customers", map[string]any{"name": name}, 200))
}

func (a *testAPI) rent(movie Movie, customer Customer) Movie {
	a.t.Helper()
	return decode[Movie](a.t, a.expect("POST", "/api/movies/"+movie.ID.Hex()+"/rent",
		map[string]any{"customerId": customer.ID.Hex()}, 200))
}

func (a *testAPI) returnCopy(movie Movie, c Copy, want int) {
	a.t.Helper()
	a.expect("POST", "/api/movies/"+movie.ID.Hex()+"/copies/"+c.ID.Hex()+"/return", nil, want)
}

func (a *testAPI) movies() []Movie {
	a.t.Helper()
	return decode[[]Movie](a.t, a.expect("GET", "/api/movies", nil, 200))
}

func (a *testAPI) customers() []Customer {
	a.t.Helper()
	return decode[[]Customer](a.t, a.expect("GET", "/api/customers", nil, 200))
}

func rentedBy(m Movie, customerID bson.ObjectID) []Copy {
	var out []Copy
	for _, c := range m.Copies {
		if c.Rental != nil && c.Rental.CustomerID == customerID {
			out = append(out, c)
		}
	}
	return out
}

func rentedCount(m Movie) int {
	n := 0
	for _, c := range m.Copies {
		if c.Rental != nil {
			n++
		}
	}
	return n
}
