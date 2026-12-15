import { useEffect, useState } from 'react'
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

function groupByCategory(tapes) {
  const groups = CATEGORIES.map((c) => ({ ...c, tapes: tapes.filter((t) => t.category === c.name) }))
  const known = new Set(CATEGORIES.map((c) => c.name))
  const others = [...new Set(tapes.map((t) => t.category || 'Uncategorized'))].filter((n) => !known.has(n))
  for (const name of others) {
    groups.push({ ...OTHER, name, tapes: tapes.filter((t) => (t.category || 'Uncategorized') === name) })
  }
  return groups.filter((g) => g.tapes.length > 0)
}

const formatDate = (iso) => new Date(iso).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })

export default function App() {
  const [tapes, setTapes] = useState([])
  const [customers, setCustomers] = useState([])
  const [customerId, setCustomerId] = useState('')

  useEffect(() => {
    fetch('/api/tapes').then((r) => r.json()).then(setTapes)
    fetch('/api/customers').then((r) => r.json()).then(setCustomers)
  }, [])

  async function update(id, action, body) {
    const res = await fetch(`/api/tapes/${id}/${action}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body ?? {}),
    })
    if (!res.ok) return
    const updated = await res.json()
    setTapes((ts) => ts.map((t) => (t.id === id ? updated : t)))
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
              <option value="">Choose…</option>
              {customers.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </label>
        </header>

        {tapes.length === 0 && (
          <p className="empty">
            <i className="fa-solid fa-ghost" /> No tapes on the shelf yet
          </p>
        )}

        <div className="categories">
          {groupByCategory(tapes).map((g) => (
            <section key={g.name} className={`category ${g.color}`}>
              <h2>
                <i className={`fa-solid ${g.icon}`} /> {g.name}
              </h2>
              <ul>
                {g.tapes.map((t) => (
                  <Tape
                    key={t.id}
                    tape={t}
                    canRent={customerId !== ''}
                    onRent={() => update(t.id, 'rent', { customerId })}
                    onReturn={() => update(t.id, 'return')}
                  />
                ))}
              </ul>
            </section>
          ))}
        </div>
      </main>
      <footer className="stripes" />
    </>
  )
}

function Tape({ tape, canRent, onRent, onReturn }) {
  const { rental } = tape
  if (!rental) {
    return (
      <li>
        <span className="title">{tape.title}</span>
        <span className="year">{tape.year}</span>
        <button onClick={onRent} disabled={!canRent} title={canRent ? '' : 'Choose a customer first'}>
          <i className="fa-solid fa-ticket" /> Rent
        </button>
      </li>
    )
  }

  const overdue = new Date(rental.dueAt) < new Date()
  return (
    <li className={`rented ${overdue ? 'overdue' : ''}`}>
      <span className="title">{tape.title}</span>
      <span className="rental-info">
        <span>
          <i className="fa-solid fa-user" /> {rental.customerName}
        </span>
        <span>Rented {formatDate(rental.rentedAt)}</span>
        <span className="due">
          {overdue && <i className="fa-solid fa-triangle-exclamation" />} Due {formatDate(rental.dueAt)}
        </span>
      </span>
      <button onClick={onReturn}>
        <i className="fa-solid fa-rotate-left" /> Return
      </button>
    </li>
  )
}
