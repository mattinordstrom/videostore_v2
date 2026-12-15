import { useState } from 'react'
import * as api from './api.js'
import { customerLabel } from './CustomersView.jsx'
import MovieModal from './MovieModal.jsx'
import {
  LateTag,
  RentButton,
  SearchBox,
  formatDate,
  freeCopies,
  groupByCategory,
  isLate,
  isOverdue,
  matchesTitle,
  usePastRentals,
} from './shared.jsx'

const HISTORY_PREVIEW = 5

export default function RentView({ movies, customers, customerId, setCustomerId, onRent, onReturn }) {
  const [selectedId, setSelectedId] = useState(null)
  const [query, setQuery] = useState('')
  const [inStockOnly, setInStockOnly] = useState(false)
  const selected = movies.find((m) => m.id === selectedId)
  const canRent = customerId !== ''

  const rentals = movies
    .flatMap((m) =>
      m.copies.map((c, i) => ({ movie: m, copy: c, number: i + 1 })).filter((r) => r.copy.rental?.customerId === customerId),
    )
    .sort((a, b) => new Date(a.copy.rental.dueAt) - new Date(b.copy.rental.dueAt))

  const overdueCount = rentals.filter((r) => isOverdue(r.copy.rental)).length

  const shelf = movies.filter((m) => matchesTitle(m, query) && (!inStockOnly || freeCopies(m) > 0))

  return (
    <>
      <div className="customer-bar">
        <label>
          <span className="label">
            <i className="fa-solid fa-id-card" /> Customer
          </span>
          <select value={customerId} onChange={(e) => setCustomerId(e.target.value)}>
            {customers.map((c) => (
              <option key={c.id} value={c.id}>
                {customerLabel(c)}
              </option>
            ))}
          </select>
        </label>
        <span className="chips">
          <span className="chip">
            <i className="fa-solid fa-tape" /> {rentals.length} out
          </span>
          {overdueCount > 0 && (
            <span className="chip overdue">
              <i className="fa-solid fa-triangle-exclamation" /> {overdueCount} overdue
            </span>
          )}
        </span>
      </div>

      <section className="counter">
        <h2>
          <i className="fa-solid fa-tape" /> Rented tapes
        </h2>
        {rentals.length === 0 ? (
          <p className="none">No tapes out</p>
        ) : (
          <ul className="customer-rentals">
            {rentals.map(({ movie, copy, number }) => {
              const overdue = isOverdue(copy.rental)
              return (
                <li key={copy.id} className={overdue ? 'overdue' : ''}>
                  <span className="title">{movie.title}</span>
                  <span className="copy">#{number}</span>
                  <span className="dates">
                    Rented {formatDate(copy.rental.rentedAt)} · Due {formatDate(copy.rental.dueAt)}
                    {overdue && (
                      <>
                        {' '}
                        <i className="fa-solid fa-triangle-exclamation" /> Overdue
                      </>
                    )}
                  </span>
                  <button onClick={() => onReturn(movie.id, copy.id)}>
                    <i className="fa-solid fa-rotate-left" /> Return
                  </button>
                </li>
              )
            })}
          </ul>
        )}
      </section>

      <PastRentals key={customerId} customerId={customerId} refreshKey={movies} />

      {movies.length === 0 ? (
        <p className="empty">
          <i className="fa-solid fa-ghost" /> No tapes on the shelf yet
        </p>
      ) : (
        <div className="list-tools shelf-tools">
          <SearchBox value={query} onChange={setQuery} placeholder="Search titles" />
          <label className="checkbox">
            <input type="checkbox" checked={inStockOnly} onChange={(e) => setInStockOnly(e.target.checked)} />
            In stock only
          </label>
        </div>
      )}

      {movies.length > 0 && shelf.length === 0 && <p className="none">No movies match</p>}

      <div className="categories">
        {groupByCategory(shelf).map((g) => (
          <section key={g.name} className={`category ${g.color}`}>
            <h2>
              <i className={`fa-solid ${g.icon}`} /> {g.name}
            </h2>
            <ul>
              {g.movies.map((m) => (
                <Movie
                  key={m.id}
                  movie={m}
                  canRent={canRent}
                  onRent={() => onRent(m.id)}
                  onOpen={() => setSelectedId(m.id)}
                />
              ))}
            </ul>
          </section>
        ))}
      </div>

      {selected && (
        <MovieModal
          movie={selected}
          canRent={canRent}
          onRent={() => onRent(selected.id)}
          onReturn={(copyId) => onReturn(selected.id, copyId)}
          onClose={() => setSelectedId(null)}
        />
      )}
    </>
  )
}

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


function PastRentals({ customerId, refreshKey }) {
  const records = usePastRentals(api.getCustomerRentals, customerId, refreshKey)
  const [showAll, setShowAll] = useState(false)
  if (records.length === 0) return null
  const shown = showAll ? records : records.slice(0, HISTORY_PREVIEW)

  return (
    <section className="counter history">
      <h2>
        <i className="fa-solid fa-clock-rotate-left" /> Past rentals
      </h2>
      <ul className="customer-rentals">
        {shown.map((r) => (
          <li key={r.id} className={isLate(r) ? 'late' : ''}>
            <span className="title">{r.movieTitle}</span>
            <span className="dates">
              Rented {formatDate(r.rentedAt)} · Returned {formatDate(r.returnedAt)}
            </span>
            {isLate(r) ? <LateTag /> : <span />}
          </li>
        ))}
      </ul>
      {records.length > HISTORY_PREVIEW && (
        <button className="link" onClick={() => setShowAll(!showAll)}>
          {showAll ? 'Show fewer' : `Show all ${records.length}`}
        </button>
      )}
    </section>
  )
}
