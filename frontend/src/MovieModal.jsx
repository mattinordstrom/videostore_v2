import { useEffect, useRef } from 'react'
import { RentButton, categoryColor, formatDate, freeCopies, isOverdue } from './shared.jsx'

export default function MovieModal({ movie, canRent, onRent, onReturn, onClose }) {
  const dialog = useRef(null)
  useEffect(() => dialog.current.showModal(), [])
  const free = freeCopies(movie)
  const color = categoryColor(movie.category)

  return (
    <dialog
      ref={dialog}
      className={`modal ${color}`}
      onClose={onClose}
      onClick={(e) => e.target === dialog.current && dialog.current.close()}
    >
      <header>
        <div>
          <h3>{movie.title}</h3>
          <p className="year">
            {movie.year} · {movie.category} · {free}/{movie.copies.length} in stock
          </p>
        </div>
        <button className="close" onClick={() => dialog.current.close()} title="Close">
          <i className="fa-solid fa-xmark" />
        </button>
      </header>

      <ul className="copies">
        {movie.copies.map((c, i) => {
          const overdue = c.rental && isOverdue(c.rental)
          return (
            <li key={c.id} className={overdue ? 'overdue' : ''}>
              <span className="copy">#{i + 1}</span>
              {c.rental ? (
                <>
                  <span>
                    <i className="fa-solid fa-user" /> {c.rental.customerName}
                    <span className="dates">
                      Rented {formatDate(c.rental.rentedAt)} · Due {formatDate(c.rental.dueAt)}
                      {overdue && (
                        <>
                          {' '}
                          <i className="fa-solid fa-triangle-exclamation" /> Overdue
                        </>
                      )}
                    </span>
                  </span>
                  <button onClick={() => onReturn(c.id)}>
                    <i className="fa-solid fa-rotate-left" /> Return
                  </button>
                </>
              ) : (
                <span className="in-stock">In stock</span>
              )}
            </li>
          )
        })}
      </ul>

      <footer>
        <RentButton free={free} canRent={canRent} onRent={onRent} />
      </footer>
    </dialog>
  )
}
