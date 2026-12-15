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
