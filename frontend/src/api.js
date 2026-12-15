async function request(method, path, body) {
  const res = await fetch(`/api${path}`, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  })
  if (!res.ok) throw new Error((await res.text()).trim() || res.statusText)
  return res.status === 204 ? null : res.json()
}

export const getMovies = () => request('GET', '/movies')
export const getCustomers = () => request('GET', '/customers')
export const rent = (movieId, customerId) => request('POST', `/movies/${movieId}/rent`, { customerId })
export const returnCopy = (movieId, copyId) => request('POST', `/movies/${movieId}/copies/${copyId}/return`)
export const createMovie = (movie) => request('POST', '/movies', movie)
export const deleteMovie = (movieId) => request('DELETE', `/movies/${movieId}`)
export const setCopies = (movieId, count) => request('PUT', `/movies/${movieId}/copies`, { count })
export const createCustomer = (customer) => request('POST', '/customers', customer)
export const updateCustomer = (id, customer) => request('PUT', `/customers/${id}`, customer)
export const deactivateCustomer = (id) => request('POST', `/customers/${id}/deactivate`)
export const reactivateCustomer = (id) => request('POST', `/customers/${id}/reactivate`)
export const getCustomerRentals = (id) => request('GET', `/customers/${id}/rentals`)
export const getMovieRentals = (id) => request('GET', `/movies/${id}/rentals`)
