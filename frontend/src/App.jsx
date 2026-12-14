import { useEffect, useState } from 'react'

export default function App() {
  const [tapes, setTapes] = useState([])

  useEffect(() => {
    fetch('/api/tapes').then((r) => r.json()).then(setTapes)
  }, [])

  return (
    <>
      <h1>Videostore</h1>
      <ul>
        {tapes.map((t) => (
          <li key={t.id}>{t.title} ({t.year})</li>
        ))}
      </ul>
    </>
  )
}
