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

export default function App() {
  const [tapes, setTapes] = useState([])

  useEffect(() => {
    fetch('/api/tapes').then((r) => r.json()).then(setTapes)
  }, [])

  async function rent(id) {
    const res = await fetch(`/api/tapes/${id}/rent`, { method: 'POST' })
    if (res.ok) setTapes(tapes.map((t) => (t.id === id ? { ...t, available: false } : t)))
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
                  <li key={t.id} className={t.available ? '' : 'rented'}>
                    <span className="title">{t.title}</span>
                    <span className="year">{t.year}</span>
                    <button onClick={() => rent(t.id)} disabled={!t.available}>
                      <i className={`fa-solid ${t.available ? 'fa-ticket' : 'fa-lock'}`} />
                      {t.available ? 'Rent' : 'Rented'}
                    </button>
                  </li>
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
