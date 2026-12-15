import { useEffect, useState } from 'react'
import '@fortawesome/fontawesome-free/css/all.min.css'
import '@fontsource/monoton'
import '@fontsource/vt323'
import './App.css'
import * as api from './api.js'
import AdminView from './AdminView.jsx'
import RentView from './RentView.jsx'

const TABS = [
  { id: 'rent', label: 'Rent', icon: 'fa-ticket' },
  { id: 'admin', label: 'Admin', icon: 'fa-screwdriver-wrench' },
]

const tabFromHash = () => (location.hash === '#admin' ? 'admin' : 'rent')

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
      if (cs.length > 0) setCustomerId(cs[0].id)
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

        {tab === 'rent' ? (
          <RentView
            movies={movies}
            customers={customers}
            customerId={customerId}
            setCustomerId={setCustomerId}
            onRent={(movieId) => run(async () => replace(await api.rent(movieId, customerId)))}
            onReturn={(movieId, copyId) => run(async () => replace(await api.returnCopy(movieId, copyId)))}
          />
        ) : (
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
