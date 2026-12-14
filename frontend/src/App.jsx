import { useEffect, useState } from 'react'
import './App.css'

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
    <main>
      <h1>Videostore</h1>
      <p className="subtitle">VHS tapes for rent</p>
      <ul>
        {tapes.map((t) => (
          <li key={t.id} className={t.available ? '' : 'rented'}>
            <span className="title">{t.title}</span>
            <span className="year">{t.year}</span>
            <button onClick={() => rent(t.id)} disabled={!t.available}>
              {t.available ? 'Rent' : 'Rented'}
            </button>
          </li>
        ))}
      </ul>
    </main>
  )
}
