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

const daysFromNow = (n) => new Date(Date.now() + n * day)

function rental(customerId, customerName, dueInDays) {
  const dueAt = daysFromNow(dueInDays)
  return { _id: new ObjectId(), customerId, customerName, rentedAt: new Date(dueAt - 3 * day), dueAt }
}

const openRecords = (movies) =>
  movies.flatMap((m) =>
    m.copies
      .filter((c) => c.rental)
      .map(({ _id: copyId, rental: { _id, ...r } }) => ({ _id, movieId: m._id, copyId, movieTitle: m.title, ...r, returnedAt: null })),
  )

function pastRecord(m, customerId, customerName, rentedDaysAgo, returnedDaysAgo) {
  const rentedAt = daysFromNow(-rentedDaysAgo)
  return {
    _id: new ObjectId(),
    movieId: m._id,
    copyId: m.copies[0]._id,
    customerId,
    customerName,
    movieTitle: m.title,
    rentedAt,
    dueAt: new Date(+rentedAt + 3 * day),
    returnedAt: daysFromNow(-returnedDaysAgo),
  }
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
  const [dieHard, aliens, future, ghostbusters] = [
    movie('Die Hard', 1988, 'Action', [null, null, null, null]),
    movie('Aliens', 1986, 'Sci-Fi', [rental(ids.marty, 'Marty McFly', 2), rental(ids.ripley, 'Ellen Ripley', 1), null]),
    movie('Back to the Future', 1985, 'Sci-Fi', [rental(ids.marty, 'Marty McFly', -1), null]),
    movie('Ghostbusters', 1984, 'Comedy', [rental(ids.ripley, 'Ellen Ripley', 2)]),
  ]
  const movies = [dieHard, aliens, future, ghostbusters]
  return {
    movies,
    rentals: [
      ...openRecords(movies),
      pastRecord(dieHard, ids.marty, 'Marty McFly', 10, 6),
      pastRecord(ghostbusters, ids.marty, 'Marty McFly', 20, 18),
      ...[30, 40, 50, 60, 70, 80].map((d) => pastRecord(dieHard, ids.ripley, 'Ellen Ripley', d, d - 1)),
    ],
    customers: [
      customer(ids.marty, 1001, 'Marty McFly', 'marty@hillvalley.example', '555-0185'),
      customer(ids.ripley, 1002, 'Ellen Ripley', 'ripley@nostromo.example', '555-0179'),
      customer(ids.ferris, 1003, 'Ferris Bueller', 'ferris@shermer.example', '555-0186'),
      customer(ids.sarah, 1004, 'Sarah Connor', 'sarah@cyberdyne.example', '555-0184', { deactivatedAt: new Date() }),
    ],
  }
}

export async function resetDb({ customers, movies, rentals = [] } = fixture()) {
  const client = await MongoClient.connect(process.env.MONGO_URI ?? 'mongodb://localhost:27017')
  try {
    const db = client.db(testDb)
    // deleteMany rather than drop, so the indexes the backend created at startup stay.
    for (const name of ['customers', 'movies', 'rentals', 'counters']) await db.collection(name).deleteMany({})
    if (customers.length) await db.collection('customers').insertMany(customers)
    if (movies.length) await db.collection('movies').insertMany(movies)
    if (rentals.length) await db.collection('rentals').insertMany(rentals)
  } finally {
    await client.close()
  }
}
