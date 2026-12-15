import { useEffect, useRef, useState } from 'react'

export const CATEGORIES = [
  { name: 'Action', icon: 'fa-explosion', color: 'red' },
  { name: 'Sci-Fi', icon: 'fa-rocket', color: 'cyan' },
  { name: 'Comedy', icon: 'fa-face-grin-squint-tears', color: 'yellow' },
]
export const OTHER = { icon: 'fa-film', color: 'purple' }

export const categoryColor = (name) => (CATEGORIES.find((c) => c.name === name) ?? OTHER).color

export function groupByCategory(movies) {
  const groups = CATEGORIES.map((c) => ({ ...c, movies: movies.filter((t) => t.category === c.name) }))
  const known = new Set(CATEGORIES.map((c) => c.name))
  const others = [...new Set(movies.map((t) => t.category || 'Uncategorized'))].filter((n) => !known.has(n))
  for (const name of others) {
    groups.push({ ...OTHER, name, movies: movies.filter((t) => (t.category || 'Uncategorized') === name) })
  }
  return groups.filter((g) => g.movies.length > 0)
}

export const formatDate = (iso) => new Date(iso).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })

export const isOverdue = (rental) => new Date(rental.dueAt) < new Date()

export const isLate = (record) => new Date(record.returnedAt) > new Date(record.dueAt)

export function usePastRentals(load, id, refreshKey) {
  const [loaded, setLoaded] = useState({ id: null, records: [] })
  useEffect(() => {
    if (!id) return
    let current = true
    load(id).then(
      (records) => current && setLoaded({ id, records: records.filter((r) => r.returnedAt) }),
      () => current && setLoaded({ id, records: [] }),
    )
    return () => {
      current = false
    }
  }, [load, id, refreshKey])
  return loaded.id === id ? loaded.records : []
}

export function LateTag() {
  return (
    <span className="late-tag">
      <i className="fa-solid fa-hourglass-end" /> Late
    </span>
  )
}

export const freeCopies = (movie) => movie.copies.filter((c) => !c.rental).length

export const rentedCopies = (movie) => movie.copies.length - freeCopies(movie)

export function RentButton({ free, canRent, onRent }) {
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

export const matchesTitle = (movie, query) => movie.title.toLowerCase().includes(query.trim().toLowerCase())

export function SearchBox({ value, onChange, placeholder }) {
  const input = useRef(null)
  useEffect(() => {
    function onKey(e) {
      if (e.key !== '/' || e.target.closest('input, textarea, select, [contenteditable], dialog')) return
      e.preventDefault()
      input.current.focus()
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [])

  return (
    <label className="search">
      <i className="fa-solid fa-magnifying-glass" />
      <input
        ref={input}
        aria-label="Search"
        placeholder={placeholder}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={(e) => e.key === 'Escape' && onChange('')}
      />
      <kbd title="Press / to search">/</kbd>
    </label>
  )
}
