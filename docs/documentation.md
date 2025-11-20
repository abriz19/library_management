# Library Management System (Console-Based)

## Features

- Add, remove, borrow, and return books
- List available books
- List borrowed books per member
- Console-based user interaction
- Uses structs, maps, slices, interfaces, and methods

## Structure

- `Book` and `Member` models
- `Library` service with full business logic
- Controller handles CLI interactions
- Main initializes library and members

## Concurrency Approach

- **Reservation Requests:** Sent to a central channel `ReserveCh` in the `Library` struct.

- **Reservation Worker:** Runs in a background Goroutine (`StartReservationWorker`) and handles each request concurrently.

- **Mutex Protection:** `library.Mu` ensures only one Goroutine updates a book’s status at a time.

- **Auto-Cancellation:** Each reservation starts a 5-second timer; if not borrowed, the reservation is cancelled automatically.

- **Borrowing Respecting Reservations:** Only the member who reserved a book can borrow it during the reservation period.

- **Concurrent Safety:** Multiple members can attempt reservations simultaneously; only one succeeds, others receive an error.
