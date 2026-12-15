# Architecture

Diagrams of how videostore_v2 fits together. They are [Mermaid](https://mermaid.js.org) blocks, which GitHub renders in place; to edit one, paste it into [mermaid.live](https://mermaid.live). Keep them in step with the code when a flow shown here changes.

## Overview

The React app holds all state in `App.jsx` and talks to the Go API through `/api`, which Vite proxies to the backend. The backend is one `http.ServeMux` built by `newServer` over four MongoDB collections.

```mermaid
flowchart LR
  subgraph browser["Browser: React (frontend/src)"]
    App["App.jsx<br/>movies, customers,<br/>selected customer, error"]
    Rent["RentView + MovieModal"]
    Cust["CustomersView"]
    Admin["AdminView"]
    Api["api.js"]
    App -- props --> Rent & Cust & Admin
    Rent & Cust & Admin -. callbacks .-> App
    App --> Api
    Rent -- "history (usePastRentals)" --> Api
  end

  Vite["Vite dev server / preview<br/>proxies /api to API_URL"]

  subgraph backend["Go API (backend/)"]
    Mux["newServer<br/>http.ServeMux"]
    MoviesGo["movies.go<br/>/api/movies…"]
    CustomersGo["customers.go<br/>/api/customers…"]
    RentalsGo["rentals.go<br/>…/rentals history"]
    Mux --> MoviesGo & CustomersGo & RentalsGo
  end

  subgraph mongo["MongoDB (docker compose)"]
    movies[("movies<br/>copies + current rentals embedded")]
    customers[("customers")]
    rentals[("rentals<br/>history")]
    counters[("counters<br/>member numbers")]
  end

  Api --> Vite --> Mux
  MoviesGo --> movies & customers & rentals
  CustomersGo --> customers & movies & rentals & counters
  RentalsGo --> rentals
```

## Data model

Copies and their current rental live inside the movie document, so renting or returning is one atomic write. The `rentals` collection is the history; each record shares its `_id` with the embedded rental it describes. Names and titles are copied into rentals so they stay readable, which is why renames have to be synced.

```mermaid
erDiagram
  CUSTOMER {
    ObjectId _id
    int memberNumber "unique, from counters"
    string name
    string email
    string phone
    date deactivatedAt "null while active"
  }
  MOVIE {
    ObjectId _id
    string title "unique"
    int year
    string category
  }
  COPY {
    ObjectId _id "embedded in movie.copies"
  }
  CURRENT_RENTAL {
    ObjectId _id "same as history record"
    ObjectId customerId
    string customerName "copy of customer name"
    date rentedAt
    date dueAt
  }
  RENTAL_RECORD {
    ObjectId _id
    ObjectId movieId
    ObjectId copyId
    ObjectId customerId
    string customerName "copy of customer name"
    string movieTitle "kept after movie is deleted"
    date rentedAt
    date dueAt
    date returnedAt "null while out"
  }
  COUNTER {
    string _id "memberNumber"
    int seq
  }

  MOVIE ||--|{ COPY : "embeds copies"
  COPY ||--o| CURRENT_RENTAL : "embeds rental, null when free"
  CUSTOMER ||--o{ CURRENT_RENTAL : "customerId"
  CUSTOMER ||--o{ RENTAL_RECORD : "customerId"
  MOVIE ||--o{ RENTAL_RECORD : "movieId"
  COPY ||--o{ RENTAL_RECORD : "copyId"
  CURRENT_RENTAL ||--o| RENTAL_RECORD : "same _id"
```

## Flows

MongoDB runs without transactions, so each flow is built from single atomic writes whose filter carries the precondition, plus checks after the write where two documents are involved.

### Rent

`POST /api/movies/{id}/rent` with `{customerId}`.

```mermaid
sequenceDiagram
  autonumber
  participant UI as Rent tab
  participant API as POST …/rent
  participant C as customers
  participant M as movies
  participant R as rentals

  UI->>API: customerId
  API->>C: find customer that is not deactivated
  alt not found or deactivated
    API-->>UI: 400
  end
  API->>M: findOneAndUpdate first copy with rental null, set rental with new _id
  alt no free copy
    API-->>UI: 409, or 404 if the movie is gone
  end
  API->>R: insert open record with the rental's _id
  Note over API,R: a failed history write is only logged, the copy is rented
  API->>C: read the customer again
  alt deactivated meanwhile
    API->>M: undoRental frees the copy
    API->>R: delete the record
    API-->>UI: 400
  else renamed meanwhile
    API->>M: syncCustomerName on current rentals
    API->>R: and on history, repeated until the name is stable
  end
  API-->>UI: 200 with the updated movie
```

### Return

`POST /api/movies/{id}/copies/{copyId}/return`, from the Rent tab's rented tapes or the movie modal.

```mermaid
sequenceDiagram
  autonumber
  participant UI as Rent tab
  participant API as POST …/return
  participant M as movies
  participant R as rentals

  UI->>API: return copy
  API->>M: findOneAndUpdate the copy if rented, set rental null, get the document from before
  alt copy not rented
    API-->>UI: 409, or 404 if the movie is gone
  end
  alt rental has an _id
    API->>R: upsert record by that _id, set returnedAt
    Note over M,R: a missing record is created, already closed
  else rental from before history existed (seed data)
    Note over API: no record to close
  end
  API-->>UI: 200 with the copy free
```

### Deactivate during a rent

Deactivate writes first and checks after; rent does the same from the other side. Whichever order the steps run in, one of the two requests sees the other and backs off, so a deactivated customer never keeps a tape. The diagram shows `POST /api/customers/{id}/deactivate` next to a rent of the same customer.

```mermaid
sequenceDiagram
  participant UI as Customers tab
  participant D as POST …/deactivate
  participant C as customers
  participant M as movies
  participant Rent as concurrent rent

  UI->>D: deactivate
  D->>C: 1. set deactivatedAt
  Rent->>M: a. take a free copy for the customer
  D->>M: 2. count copies rented by the customer
  alt any tapes out
    D->>C: unset deactivatedAt, only if it is still ours
    D-->>UI: 409
  else none
    D-->>UI: 200
  end
  Rent->>C: b. read the customer again
  Note over D,Rent: If a runs before 2, deactivate sees the tape and backs off.<br/>Otherwise b runs after 1, rent sees deactivatedAt and undoes its rental.
```

## States

### Copy

```mermaid
stateDiagram-v2
  direction LR
  [*] --> Free: add movie or raise copies
  Free --> Rented: rent
  Rented --> Free: return
  Free --> [*]: lower copies or delete movie
  note right of Rented
    can't be removed,
    and the movie can't be deleted
  end note
```

### Customer

```mermaid
stateDiagram-v2
  direction LR
  [*] --> Active: create, member number assigned
  Active --> Deactivated: deactivate, only with no tapes out
  Deactivated --> Active: reactivate
  note right of Deactivated
    never deleted, can't rent,
    hidden from the Rent picker
  end note
```
