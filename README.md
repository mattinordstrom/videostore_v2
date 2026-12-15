# videostore_v2

```sh
docker compose up -d                      # MongoDB
cd backend && go run .                    # API on :8080
cd frontend && npm install && npm run dev # UI on :5173
```

The database starts empty. To add the sample tapes from `seed/tapes.json`:

```sh
docker compose exec -T mongo mongoimport --db videostore --collection tapes \
  --jsonArray --mode upsert --upsertFields title < seed/tapes.json
```

Running it again resets the sample tapes (including rented status) without creating duplicates.

## Database shell

```sh
docker compose exec mongo mongosh videostore
```

```js
db.tapes.find({ title: "Die Hard" })
db.tapes.insertOne({ title: "RoboCop", year: 1987, category: "Action", available: true })
db.tapes.updateOne({ title: "Die Hard" }, { $set: { available: true } })
db.tapes.deleteOne({ title: "RoboCop" })
db.tapes.drop()
```

For a GUI, use [MongoDB Compass](https://www.mongodb.com/docs/compass/install/?operating-system=linux&package-type=.deb) and connect to `mongodb://localhost:27017`.
