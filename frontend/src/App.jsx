import { useEffect, useRef, useState } from 'react'
import '@fortawesome/fontawesome-free/css/all.min.css'
import '@fontsource/monoton'
import '@fontsource/vt323'
import './App.css'

const CATEGORIES = [
  { name: 'Action', icon: 'fa-explosion', color: 'red' },
  { name: 'Sci-Fi', icon: 'fa-rocket', color: 'cyan' },
  { name: 'Comedy', icon: 'fa-face-grin-squint-tears', color: 'yellow' },
]
const OTHER = { icon: 'fa-film', color: 'purple' }

function groupByCategory(movies) {
  const groups = CATEGORIES.map((c) => ({ ...c, movies: movies.filter((t) => t.category === c.name) }))
  const known = new Set(CATEGORIES.map((c) => c.name))
  const others = [...new Set(movies.map((t) => t.category || 'Uncategorized'))].filter((n) => !known.has(n))
  for (const name of others) {
    groups.push({ ...OTHER, name, movies: movies.filter((t) => (t.category || 'Uncategorized') === name) })
  }
  return groups.filter((g) => g.movies.length > 0)
}

const formatDate = (iso) => new Date(iso).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })

export default function App() {
  const [movies, setMovies] = useState([])
  const [customers, setCustomers] = useState([])
  const [customerId, setCustomerId] = useState('')
  const [selectedId, setSelectedId] = useState(null)
  const selected = movies.find((m) => m.id === selectedId)

  useEffect(() => {
    fetch('/api/movies').then((r) => r.json()).then(setMovies)
    fetch('/api/customers')
      .then((r) => r.json())
      .then((cs) => {
        setCustomers(cs)
        if (cs.length > 0) setCustomerId(cs[0].id)
      })
  }, [])

  async function update(id, path, body) {
    const res = await fetch(`/api/movies/${id}/${path}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body ?? {}),
    })
    if (!res.ok) return
    const updated = await res.json()
    setMovies((ms) => ms.map((m) => (m.id === id ? updated : m)))
  }

  return (
    <>
      <div className="stripes" />
      <main>
        <header>
          <i className="fa-solid fa-video logo" />
          <h1>
            Retro <span className="vhs">VHS</span> Rental
          </h1>
          <p className="subtitle">Best movies from the 80s and 90s</p>
          <label className="customer">
            <i className="fa-solid fa-id-card" /> Customer
            <select value={customerId} onChange={(e) => setCustomerId(e.target.value)}>
              {customers.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </label>
        </header>

        {movies.length === 0 && (
          <p className="empty">
            <i className="fa-solid fa-ghost" /> No tapes on the shelf yet
          </p>
        )}

        <div className="categories">
          {groupByCategory(movies).map((g) => (
            <section key={g.name} className={`category ${g.color}`}>
              <h2>
                <i className={`fa-solid ${g.icon}`} /> {g.name}
              </h2>
              <ul>
                {g.movies.map((m) => (
                  <Movie
                    key={m.id}
                    movie={m}
                    canRent={customerId !== ''}
                    onRent={() => update(m.id, 'rent', { customerId })}
                    onOpen={() => setSelectedId(m.id)}
                  />
                ))}
              </ul>
            </section>
          ))}
        </div>
      </main>
      <footer className="stripes" />

      {selected && (
        <MovieModal
          movie={selected}
          canRent={customerId !== ''}
          onRent={() => update(selected.id, 'rent', { customerId })}
          onReturn={(copyId) => update(selected.id, `copies/${copyId}/return`)}
          onClose={() => setSelectedId(null)}
        />
      )}
    </>
  )
}

function RentButton({ free, canRent, onRent }) {
  return (
    <button
      onClick={(e) => {
        e.stopPropagation()
        onRent()
      }}
      disabled={!canRent || free === 0}
      title={canRent ? '' : 'Choose a customer first'}
    >
      <i className={`fa-solid ${free === 0 ? 'fa-lock' : 'fa-ticket'}`} /> {free === 0 ? 'Out' : 'Rent'}
    </button>
  )
}

const freeCopies = (movie) => movie.copies.filter((c) => !c.rental).length

function Movie({ movie, canRent, onRent, onOpen }) {
  const free = freeCopies(movie)
  return (
    <li
      className={`movie ${free === 0 ? 'sold-out' : ''}`}
      tabIndex={0}
      onClick={onOpen}
      onKeyDown={(e) => e.key === 'Enter' && onOpen()}
    >
      <span className="title">{movie.title}</span>
      <span className="meta">
        <span className="year">{movie.year}</span>
        <span className="stock" title="Copies in stock">
          {free}/{movie.copies.length}
        </span>
      </span>
      <RentButton free={free} canRent={canRent} onRent={onRent} />
    </li>
  )
}

function MovieModal({ movie, canRent, onRent, onReturn, onClose }) {
  const dialog = useRef(null)
  useEffect(() => dialog.current.showModal(), [])
  const free = freeCopies(movie)
  const color = (CATEGORIES.find((c) => c.name === movie.category) ?? OTHER).color

  return (
    <dialog
      ref={dialog}
      className={`modal ${color}`}
      onClose={onClose}
      onClick={(e) => e.target === dialog.current && dialog.current.close()}
    >
      <header>
        <div>
          <h3>{movie.title}</h3>
          <p className="year">
            {movie.year} · {movie.category} · {free}/{movie.copies.length} in stock
          </p>
        </div>
        <button className="close" onClick={() => dialog.current.close()} title="Close">
          <i className="fa-solid fa-xmark" />
        </button>
      </header>

      <ul className="copies">
        {movie.copies.map((c, i) => {
          const overdue = c.rental && new Date(c.rental.dueAt) < new Date()
          return (
            <li key={c.id} className={overdue ? 'overdue' : ''}>
              <span className="copy">#{i + 1}</span>
              {c.rental ? (
                <>
                  <span>
                    <i className="fa-solid fa-user" /> {c.rental.customerName}
                    <span className="dates">
                      Rented {formatDate(c.rental.rentedAt)} · Due {formatDate(c.rental.dueAt)}
                      {overdue && (
                        <>
                          {' '}
                          <i className="fa-solid fa-triangle-exclamation" /> Overdue
                        </>
                      )}
                    </span>
                  </span>
                  <button onClick={() => onReturn(c.id)}>
                    <i className="fa-solid fa-rotate-left" /> Return
                  </button>
                </>
              ) : (
                <span className="in-stock">In stock</span>
              )}
            </li>
          )
        })}
      </ul>

      <footer>
        <RentButton free={free} canRent={canRent} onRent={onRent} />
      </footer>
    </dialog>
  )
}
