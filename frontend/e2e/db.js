import { MongoClient, ObjectId } from 'mongodb'

export const testDb = 'videostore_test'

const day = 24 * 60 * 60 * 1000

export const ids = {
  marty: new ObjectId(),
  ripley: new ObjectId(),
  ferris: new ObjectId(),
  sarah: new ObjectId(),
}

const customer = (_id, memberNumber, name, email, phone, extra = {}) => ({ _id, memberNumber, name, email, phone, ...extra })

function rental(customerId, customerName, dueInDays) {
  const dueAt = new Date(Date.now() + dueInDays * day)
  return { customerId, customerName, rentedAt: new Date(dueAt - 3 * day), dueAt }
}

const movie = (title, year, category, rentals) => ({
  _id: new ObjectId(),
  title,
  year,
  category,
  copies: rentals.map((r) => ({ _id: new ObjectId(), rental: r })),
})

// Dates are relative to now so overdue rentals stay overdue whenever the tests run.
export function fixture() {
  return {
    customers: [
      customer(ids.marty, 1001, 'Marty McFly', 'marty@hillvalley.example', '555-0185'),
      customer(ids.ripley, 1002, 'Ellen Ripley', 'ripley@nostromo.example', '555-0179'),
      customer(ids.ferris, 1003, 'Ferris Bueller', 'ferris@shermer.example', '555-0186'),
      customer(ids.sarah, 1004, 'Sarah Connor', 'sarah@cyberdyne.example', '555-0184', { deactivatedAt: new Date() }),
    ],
    movies: [
      movie('Die Hard', 1988, 'Action', [null, null, null, null]),
      movie('Aliens', 1986, 'Sci-Fi', [
        rental(ids.marty, 'Marty McFly', 2),
        rental(ids.ripley, 'Ellen Ripley', 1),
        null,
      ]),
      movie('Back to the Future', 1985, 'Sci-Fi', [rental(ids.marty, 'Marty McFly', -1), null]),
      movie('Ghostbusters', 1984, 'Comedy', [rental(ids.ripley, 'Ellen Ripley', 2)]),
    ],
  }
}

export async function resetDb({ customers, movies } = fixture()) {
  const client = await MongoClient.connect(process.env.MONGO_URI ?? 'mongodb://localhost:27017')
  try {
    const db = client.db(testDb)
    // deleteMany rather than drop, so the indexes the backend created at startup stay.
    for (const name of ['customers', 'movies', 'counters']) await db.collection(name).deleteMany({})
    if (customers.length) await db.collection('customers').insertMany(customers)
    if (movies.length) await db.collection('movies').insertMany(movies)
  } finally {
    await client.close()
  }
}
