import { useState } from 'react'
import { CATEGORIES, SearchBox, categoryColor, matchesTitle, rentedCopies } from './shared.jsx'

const EMPTY = { title: '', year: '', category: CATEGORIES[0].name, copies: 3 }

export default function AdminView({ movies, onCreate, onDelete, onSetCopies }) {
  const [form, setForm] = useState(EMPTY)
  const [query, setQuery] = useState('')
  const set = (field) => (e) => setForm({ ...form, [field]: e.target.value })

  async function submit(e) {
    e.preventDefault()
    const ok = await onCreate({
      title: form.title,
      year: Number(form.year),
      category: form.category,
      copies: Number(form.copies),
    })
    if (ok) setForm(EMPTY)
  }

  const sorted = movies.filter((m) => matchesTitle(m, query)).sort((a, b) => a.title.localeCompare(b.title))

  return (
    <div className="admin">
      <section>
        <h2>
          <i className="fa-solid fa-plus" /> Add movie
        </h2>
        <form className="add-form" onSubmit={submit}>
          <label>
            Title
            <input value={form.title} onChange={set('title')} required />
          </label>
          <label>
            Year
            <input type="number" min="1900" max="2100" value={form.year} onChange={set('year')} required />
          </label>
          <label>
            Category
            <select value={form.category} onChange={set('category')}>
              {CATEGORIES.map((c) => (
                <option key={c.name}>{c.name}</option>
              ))}
            </select>
          </label>
          <label>
            Copies
            <input type="number" min="1" value={form.copies} onChange={set('copies')} required />
          </label>
          <button type="submit">
            <i className="fa-solid fa-plus" /> Add
          </button>
        </form>
      </section>

      <section>
        <h2>
          <i className="fa-solid fa-box-archive" /> Catalogue
        </h2>
        <div className="list-tools">
          <SearchBox value={query} onChange={setQuery} placeholder="Search titles" />
        </div>
        <table className="catalogue">
          <thead>
            <tr>
              <th>Title</th>
              <th>Year</th>
              <th>Category</th>
              <th>Rented</th>
              <th>Copies</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {sorted.map((m) => (
              <CatalogueRow key={m.id} movie={m} onDelete={onDelete} onSetCopies={onSetCopies} />
            ))}
          </tbody>
        </table>
        {movies.length > 0 && sorted.length === 0 && <p className="none">No movies match</p>}
      </section>
    </div>
  )
}

function CatalogueRow({ movie, onDelete, onSetCopies }) {
  const rented = rentedCopies(movie)
  const [count, setCount] = useState(movie.copies.length)
  const [prevTotal, setPrevTotal] = useState(movie.copies.length)
  if (prevTotal !== movie.copies.length) {
    setPrevTotal(movie.copies.length)
    setCount(movie.copies.length)
  }
  const changed = Number(count) !== movie.copies.length

  function remove() {
    if (window.confirm(`Delete "${movie.title}" and all its copies?`)) onDelete(movie.id)
  }

  return (
    <tr className={categoryColor(movie.category)}>
      <td className="title">{movie.title}</td>
      <td>{movie.year}</td>
      <td className="category-name">{movie.category}</td>
      <td>
        {rented}/{movie.copies.length}
      </td>
      <td>
        <form
          className="copies-form"
          onSubmit={(e) => {
            e.preventDefault()
            onSetCopies(movie.id, Number(count))
          }}
        >
          <input type="number" min={Math.max(1, rented)} value={count} onChange={(e) => setCount(e.target.value)} />
          <button type="submit" disabled={!changed} title="Save copies">
            <i className="fa-solid fa-floppy-disk" />
          </button>
        </form>
      </td>
      <td>
        <button
          className="delete"
          onClick={remove}
          disabled={rented > 0}
          title={rented > 0 ? 'Copies are still rented out' : 'Delete movie'}
        >
          <i className="fa-solid fa-trash" />
        </button>
      </td>
    </tr>
  )
}
