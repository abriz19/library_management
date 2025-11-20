// concurrency/reservation_worker.go
package concurrency

import (
	"errors"
	"library_management/models"
	"library_management/services"
	"sync"
	"time"
)

func StartReservationWorker(lib *services.Library) {
	timers := make(map[int]*time.Timer)
	var timersMu sync.Mutex

	for req := range lib.ReserveCh {
		go func(r services.ReservationRequest) {	
			lib.Mu.Lock()
			book, exists := lib.Books[r.BookID]
			if !exists {
				r.ResponseCh <- errors.New("book not found")
				lib.Mu.Unlock()
				return
			}
			if book.Status != string(models.BookAvailable) || book.ReservedBy != nil {
				r.ResponseCh <- errors.New("book is not available for reservation")
				lib.Mu.Unlock()
				return
			}

			book.Status = string(models.BookReserved)
			book.ReservedBy = &r.MemberID 
			lib.Books[r.BookID] = book
			lib.Mu.Unlock()

			timersMu.Lock()
			if oldTimer, ok := timers[r.BookID]; ok {
				oldTimer.Stop()
			}

			timer := time.AfterFunc(5*time.Second, func() {
				lib.Mu.Lock()
				defer lib.Mu.Unlock()

				if b, ok := lib.Books[r.BookID]; ok &&
					b.Status == string(models.BookReserved) &&
					b.ReservedBy != nil && *b.ReservedBy == r.MemberID {

					b.Status = string(models.BookAvailable)
					b.ReservedBy = nil
					lib.Books[r.BookID] = b

					println("\n[Auto-Cancel] Book ID", r.BookID, "reservation expired after 5 seconds")
				}

				timersMu.Lock()
				delete(timers, r.BookID)
				timersMu.Unlock()
			})

			timers[r.BookID] = timer
			timersMu.Unlock()

			r.ResponseCh <- nil
		}(req)
	}
}