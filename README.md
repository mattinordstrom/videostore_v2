# videostore_v2

```sh
docker compose up -d                      # MongoDB
cd backend && go run .                    # API on :8080
cd frontend && npm install && npm run dev # UI on :5173
```

## Database shell

```sh
docker compose exec mongo mongosh videostore
```

```js
db.tapes.find({ title: "Die Hard" })
db.tapes.insertOne({ title: "Aliens", year: 1986, available: true })
db.tapes.updateOne({ title: "Die Hard" }, { $set: { available: true } })
db.tapes.deleteOne({ title: "Aliens" })
```

For a GUI, use [MongoDB Compass](https://www.mongodb.com/docs/compass/install/?operating-system=linux&package-type=.deb) and connect to `mongodb://localhost:27017`.
