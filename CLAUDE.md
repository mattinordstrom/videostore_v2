# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

A VHS rental store: Go API (`backend/`, stdlib `net/http` + mongo-driver v2) over MongoDB, React 19 + Vite UI (`frontend/`, plain JS/JSX). The README has the full API table and Mongo shell snippets.

Scope: no prices, payments or late fees. Overdue is shown, never charged.

## Commands

```sh
docker compose up -d                      # MongoDB on :27017 (needed for dev and all tests)
cd backend && go run .                    # API on :8080
cd frontend && npm run dev                # UI on :5173, proxies /api to API_URL (default :8080)
cd frontend && npm run build
```

Tests:

```sh
cd backend && go test ./...                       # skipped, not failed, if MongoDB is unreachable
cd backend && go test -run TestParallelRent ./... # single test
cd frontend && npx playwright install chromium    # once per machine
cd frontend && npm run test:e2e                   # Playwright (Chromium)
cd frontend && npx playwright test e2e/rent.spec.js -g "<test name>"
```

No linter or formatter is configured. JSX style is mixed: `CustomersView.jsx` uses double quotes and semicolons, the other files single quotes and no semicolons.

The backlog is GitHub issues; commits that finish one end with `Closes #N`.

## Architecture

**Data model.** Two collections, `movies` and `customers` (plus `counters` for member numbers). Copies are embedded in the movie document: `movie.copies[] = {_id, rental}` where `rental` is `null` when the copy is free, or `{customerId, customerName, rentedAt, dueAt}`. The embedded `rental` is the source of truth for whether a copy is out. `customerName` is denormalized into the rental, so `PUT /api/customers/{id}` also rewrites it on that customer's current rentals and history.

**Rental history.** The `rentals` collection (`rentals.go`) holds one record per rental: `{_id, movieId, copyId, customerId, customerName, movieTitle, rentedAt, dueAt, returnedAt}`. The record's `_id` equals the embedded rental's `_id`, which is how rent finds which copy it got. Records are written after the copy update succeeds (no transactions); a failed history write is logged, not returned as an error. Return closes the open record by `copyId` + `returnedAt: null`, so rentals from before history existed (the seed data) still return fine without a record. Records outlive deleted movies.

**Concurrency without transactions.** Movie state changes are a single atomic write whose filter encodes the precondition (e.g. rent filters on `copies.rental: null` and sets `copies.$.rental`; return uses `$elemMatch` on a rented copy; delete requires no rented copies). `updateMovie` in `movies.go` runs this and, on no match, `notFoundOrConflict` does a second lookup to return 404 vs 409. Keep new mutations in this pattern; the `TestParallel*` tests check it. Exceptions:
- Set copies reads first, then `$pull`s; safe because the pull condition includes `rental: null`.
- Customer edit is three writes (customer, then `customerName` on current rentals and history).
- Rent and return write the history record after the movie update.
- Deactivate counts tapes out, then sets `deactivatedAt`. It races with a concurrent rent (a deactivated customer can end up with a tape out); not covered by tests.

**Referential integrity is in the API.** Mongo has no foreign keys, so: renting checks the customer exists and is not deactivated; customers are deactivated (`deactivatedAt`), never deleted; deactivation is refused while they have tapes out.

**Member numbers** start at 1001 and come from `counters._id = "memberNumber"`. `nextMemberNumber` first `$max`es the counter up to the highest existing number so it catches up with customers imported via `mongoimport` (seed data), and creation retries on duplicate-key.

**Indexes** (unique title, partial unique memberNumber) are created in `newServer` on startup, which both `main` and the tests call.

**Frontend.** `App.jsx` owns all state (movies, customers, selected customer, error) and passes callbacks to the three tab views (`RentView`, `CustomersView`, `AdminView`); tabs are driven by `location.hash`. Mutations go through `run()`, which shows errors in a banner, and the API's returned document replaces the local copy (no refetch, except after a customer edit since rentals' names change). `api.js` throws the response body text as the error message, so backend `http.Error` messages are user-facing. Derived values (tapes out per customer, free copies, overdue) are computed client-side from the movies list; helpers are in `shared.jsx`. History is fetched separately with `usePastRentals`, refetched whenever the movies state changes.

## Tests

- **Backend** (`helpers_test.go`): each test calls `newTestAPI(t)`, which marks it parallel, creates a throwaway `videostore_test_<id>` database (at most 8 at once via `databaseSlots`, since each holds open files in MongoDB), and serves `newServer` via `httptest`. Use `a.expect(method, path, body, status)` for requests; use `a.call` from goroutines (`expect` calls `t.Fatal`), and `a.in(t).expect(...)` inside subtests so failures go to the subtest's `t`.
- **E2E**: `playwright.config.js` starts its own backend on :18081 against `videostore_test` and a production build via `vite preview` on :14174, so dev servers and the dev DB are untouched. Tests run with one worker because each one resets `videostore_test` from the fixture in `e2e/db.js` (named customers in `ids`, dates relative to now). E2E needs the `mongodb` devDependency to seed directly.
