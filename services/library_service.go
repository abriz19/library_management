package services

import (
	"errors"
	"library_management/models"
	"sync"
)

type LibraryManager interface {
	AddBook(book models.Book)
	RemoveBook(bookID int)
	BorrowBook(bookID, memberID int) error
	ReturnBook(bookID, memberID int) error
	ListAvailableBooks() []models.Book
	ListBorrowedBooks(memberID int) []models.Book
	RegisterMember(member models.Member)
	GetMember(memberID int) (models.Member, bool)
	ReserveBook(bookID, memberID int) error
}

type ReservationRequest struct {
	BookID     int
	MemberID   int
	ResponseCh chan error 
}

type Library struct {
	Books     map[int]models.Book
	Members   map[int]models.Member
	Mu        sync.RWMutex
	ReserveCh chan ReservationRequest 
}

func NewLibrary() *Library {
	lib := &Library{
		Books:     make(map[int]models.Book),
		Members:   make(map[int]models.Member),
		ReserveCh: make(chan ReservationRequest, 100), 
		Mu:        sync.RWMutex{},                     
	}
	return lib
}

func (l *Library) AddBook(book models.Book) {
	l.Mu.Lock()
	defer l.Mu.Unlock()
	book.Status = string(models.BookAvailable)
	book.ReservedBy = nil
	l.Books[book.ID] = book
}

func (l *Library) RemoveBook(bookID int) {
	delete(l.Books, bookID)
}

func (l *Library) RegisterMember(member models.Member) {
	l.Members[member.ID] = member
}

func (l *Library) GetMember(memberID int) (models.Member, bool) {
	m, ok := l.Members[memberID]
	return m, ok
}

func (l *Library) BorrowBook(bookID, memberID int) error {
	book, exists := l.Books[bookID]
	if !exists {
		return errors.New("book not found")
	}
	if book.Status == string(models.BookBorrowed) {
		return errors.New("book is already borrowed")
	}
	member, exists := l.Members[memberID]
	if !exists {
		return errors.New("member not found")
	}

	book.Status = "Borrowed"
	l.Books[bookID] = book

	member.BorrowedBooks = append(member.BorrowedBooks, book)
	l.Members[memberID] = member

	return nil
}

func (l *Library) ReturnBook(bookID, memberID int) error {
	book, exists := l.Books[bookID]
	if !exists {
		return errors.New("book not found")
	}
	if book.Status == string(models.BookAvailable) {
		return errors.New("book is not borrowed")
	}

	member, exists := l.Members[memberID]
	if !exists {
		return errors.New("member not found")
	}

	newBorrowed := []models.Book{}
	for _, b := range member.BorrowedBooks {
		if b.ID != bookID {
			newBorrowed = append(newBorrowed, b)
		}
	}
	member.BorrowedBooks = newBorrowed
	l.Members[memberID] = member

	book.Status = "Available"
	l.Books[bookID] = book

	return nil
}

func (l *Library) ListAvailableBooks() []models.Book {
	var available []models.Book
	for _, book := range l.Books {
		if book.Status == string(models.BookAvailable) {
			available = append(available, book)
		}
	}
	return available
}

func (l *Library) ListBorrowedBooks(memberID int) []models.Book {
	if member, ok := l.Members[memberID]; ok {
		return member.BorrowedBooks
	}
	return []models.Book{}
}

// ReserveBook sends a reservation request to the concurrent worker
func (l *Library) ReserveBook(bookID, memberID int) error {
	responseCh := make(chan error, 1)
	req := ReservationRequest{
		BookID:     bookID,
		MemberID:   memberID,
		ResponseCh: responseCh,
	}
	l.ReserveCh <- req
	return <-responseCh
}