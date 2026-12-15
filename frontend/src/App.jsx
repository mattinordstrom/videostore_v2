import { useEffect, useState } from 'react'
import '@fortawesome/fontawesome-free/css/all.min.css'
import '@fontsource/monoton'
import '@fontsource/vt323'
import './App.css'
import * as api from './api.js'
import AdminView from './AdminView.jsx'
import CustomersView from './CustomersView.jsx'
import RentView from './RentView.jsx'

const TABS = [
  { id: 'rent', label: 'Rent', icon: 'fa-ticket' },
  { id: 'customers', label: 'Customers', icon: 'fa-users' },
  { id: 'admin', label: 'Admin', icon: 'fa-screwdriver-wrench' },
]

const tabFromHash = () => TABS.find((t) => `#${t.id}` === location.hash)?.id ?? 'rent'

const isActive = (c) => !c.deactivatedAt

export default function App() {
  const [tab, setTab] = useState(tabFromHash)
  const [movies, setMovies] = useState([])
  const [customers, setCustomers] = useState([])
  const [customerId, setCustomerId] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    const onHash = () => setTab(tabFromHash())
    window.addEventListener('hashchange', onHash)
    return () => window.removeEventListener('hashchange', onHash)
  }, [])

  useEffect(() => {
    api.getMovies().then(setMovies, (e) => setError(e.message))
    api.getCustomers().then((cs) => {
      setCustomers(cs)
      setCustomerId(cs.find(isActive)?.id ?? '')
    }, (e) => setError(e.message))
  }, [])

  async function run(action) {
    setError('')
    try {
      await action()
      return true
    } catch (e) {
      setError(e.message)
      return false
    }
  }

  const replaceCustomer = (updated) => setCustomers((cs) => cs.map((c) => (c.id === updated.id ? updated : c)))

  const tapesOut = {}
  for (const m of movies) {
    for (const c of m.copies) {
      if (c.rental) tapesOut[c.rental.customerId] = (tapesOut[c.rental.customerId] ?? 0) + 1
    }
  }

  const replace = (updated) => setMovies((ms) => ms.map((m) => (m.id === updated.id ? updated : m)))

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
        </header>

        <nav className="tabs">
          {TABS.map((t) => (
            <a key={t.id} href={`#${t.id}`} className={tab === t.id ? 'active' : ''}>
              <i className={`fa-solid ${t.icon}`} /> {t.label}
            </a>
          ))}
        </nav>

        {error && (
          <p className="error" onClick={() => setError('')}>
            <i className="fa-solid fa-triangle-exclamation" /> {error}
          </p>
        )}

        {tab === 'rent' && (
          <RentView
            movies={movies}
            customers={customers.filter(isActive)}
            customerId={customerId}
            setCustomerId={setCustomerId}
            onRent={(movieId) => run(async () => replace(await api.rent(movieId, customerId)))}
            onReturn={(movieId, copyId) => run(async () => replace(await api.returnCopy(movieId, copyId)))}
          />
        )}
        {tab === 'customers' && (
          <CustomersView
            customers={customers}
            tapesOut={tapesOut}
            onCreate={(customer) =>
              run(async () => {
                const created = await api.createCustomer(customer)
                setCustomers((cs) => [...cs, created])
                if (!customerId) setCustomerId(created.id)
              })
            }
            onUpdate={(id, customer) =>
              run(async () => {
                try {
                  replaceCustomer(await api.updateCustomer(id, customer))
                } catch (e) {
                  // A failed edit may have saved part of the change, so show what the server has.
                  api.getCustomers().then(setCustomers, () => {})
                  throw e
                }
                api.getMovies().then(setMovies, (e) => setError(e.message))
              })
            }
            onDeactivate={(id) =>
              run(async () => {
                replaceCustomer(await api.deactivateCustomer(id))
                if (customerId === id) setCustomerId(customers.find((c) => c.id !== id && isActive(c))?.id ?? '')
              })
            }
            onReactivate={(id) =>
              run(async () => {
                replaceCustomer(await api.reactivateCustomer(id))
                if (!customerId) setCustomerId(id)
              })
            }
            onRentFor={(id) => {
              setCustomerId(id)
              location.hash = '#rent'
            }}
          />
        )}
        {tab === 'admin' && (
          <AdminView
            movies={movies}
            onCreate={(movie) =>
              run(async () => {
                const created = await api.createMovie(movie)
                setMovies((ms) => [...ms, created])
              })
            }
            onDelete={(movieId) =>
              run(async () => {
                await api.deleteMovie(movieId)
                setMovies((ms) => ms.filter((m) => m.id !== movieId))
              })
            }
            onSetCopies={(movieId, count) => run(async () => replace(await api.setCopies(movieId, count)))}
          />
        )}
      </main>
      <footer className="stripes" />
    </>
  )
}
