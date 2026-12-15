# videostore_v2

```sh
docker compose up -d                      # MongoDB
cd backend && go run .                    # API on :8080
cd frontend && npm install && npm run dev # UI on :5173
```

The database starts empty. To add the sample customers and movies from `seed/`:

```sh
docker compose exec -T mongo mongoimport --db videostore --collection customers \
  --jsonArray --mode upsert < seed/customers.json
docker compose exec -T mongo mongoimport --db videostore --collection movies \
  --jsonArray --mode upsert --upsertFields title < seed/movies.json
```

Running them again resets the sample data (including current rentals) without creating duplicates. Rental history isn't seeded; it builds up as tapes are rented and returned.

The UI has three tabs: **Rent** (pick a customer, rent and return tapes), **Customers** (add, edit, deactivate customers) and **Admin** (add and delete movies, change number of copies).

Every tab has a search field: press `/` to focus it and `Esc` to clear it. The Rent shelf can also be limited to movies in stock.

Customers are deactivated rather than deleted, so rentals never point at a missing customer. A customer with tapes out can't be deactivated, and deactivated customers can't rent. Member numbers come from a counter in the `counters` collection, which catches up with imported customers.

Every rent adds an entry to the `rentals` collection and every return closes it, so the Rent tab can show a customer's past rentals (late returns marked) and the movie modal a movie's history. Lateness is only shown, never charged.

The backend reads `MONGO_URI` (default `mongodb://localhost:27017`), `MONGO_DB` (default `videostore`) and `PORT` (default `8080`).

## Tests

```sh
docker compose up -d
cd backend && go test ./...
```

The tests run the API against the compose MongoDB, each in its own `videostore_test_<id>` database that is dropped afterwards. They are skipped if MongoDB isn't reachable.

End-to-end tests with Playwright (Chromium):

```sh
docker compose up -d
cd frontend
npx playwright install chromium   # first time only
npm run test:e2e
```

Playwright starts its own backend on :18081 with the `videostore_test` database and a production build of the UI on :14174, so it doesn't touch your dev database or servers. Each test resets `videostore_test` with a small fixture from `frontend/e2e/db.js`, with dates relative to now so overdue rentals stay overdue. The dev server and preview proxy `/api` to `API_URL` (default `http://localhost:8080`).

Diagrams of the architecture, data model and main flows are in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

GitHub renders them in place. To render them locally as SVG files (one per diagram, in `/tmp/arch/`):

```sh
mkdir -p /tmp/arch
npx -p @mermaid-js/mermaid-cli mmdc -p docs/puppeteer-config.json -i docs/ARCHITECTURE.md -o /tmp/arch/ARCHITECTURE.md
```

`docs/puppeteer-config.json` starts the renderer's Chrome with `--no-sandbox`, because Ubuntu 23.10+ blocks the user namespaces its sandbox needs. That's fine here since it only renders this local file.

To view them, open `file:///tmp/arch/` in a browser and click an `ARCHITECTURE-N.svg`; they are numbered in the order they appear in the doc.

## API

| Method | Path | |
|---|---|---|
| GET | `/api/movies` | All movies with their copies |
| POST | `/api/movies` | Add a movie: `{title, year, category, copies}` (1–1000 copies) |
| DELETE | `/api/movies/{id}` | Delete a movie (409 while copies are rented) |
| PUT | `/api/movies/{id}/copies` | Set number of copies: `{count}`, 1–1000 (only free copies are removed; 409 if the copies changed meanwhile) |
| POST | `/api/movies/{id}/rent` | Rent any free copy: `{customerId}` |
| POST | `/api/movies/{id}/copies/{copyId}/return` | Return a copy |
| GET | `/api/customers` | All customers, including deactivated |
| POST | `/api/customers` | Add a customer: `{name, email, phone}` (member number is assigned) |
| PUT | `/api/customers/{id}` | Edit a customer: `{name, email, phone}` (also renames them on rentals and history) |
| POST | `/api/customers/{id}/deactivate` | Deactivate (409 while they have tapes out) |
| POST | `/api/customers/{id}/reactivate` | Reactivate |
| GET | `/api/customers/{id}/rentals` | A customer's rental history, newest first |
| GET | `/api/movies/{id}/rentals` | A movie's rental history, newest first |

## Database shell

```sh
docker compose exec mongo mongosh videostore
```

```js
db.movies.find({ title: "Die Hard" })
db.movies.insertOne({ title: "RoboCop", year: 1987, category: "Action",
  copies: [{ _id: ObjectId(), rental: null }, { _id: ObjectId(), rental: null }] })
db.movies.updateOne({ title: "RoboCop" }, { $push: { copies: { _id: ObjectId(), rental: null } } })  // add a copy
db.movies.find({ "copies.rental.dueAt": { $lt: new Date() } })  // movies with overdue copies
db.movies.deleteOne({ title: "RoboCop" })
db.movies.drop()
```

For a GUI, use [MongoDB Compass](https://www.mongodb.com/docs/compass/install/?operating-system=linux&package-type=.deb) and connect to `mongodb://localhost:27017`.
