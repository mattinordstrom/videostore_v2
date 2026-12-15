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

Running them again resets the sample data (including rentals) without creating duplicates.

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
