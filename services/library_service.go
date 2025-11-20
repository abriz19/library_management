package services

import (
	"errors"
	"library_management/models"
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
}

type Library struct {
	books   map[int]models.Book   
	members map[int]models.Member 
}

func NewLibrary() *Library {
	return &Library{
		books:   make(map[int]models.Book),
		members: make(map[int]models.Member),
	}
}

func (l *Library) AddBook(book models.Book) {
	book.Status = "Available"
	l.books[book.ID] = book
}

func (l *Library) RemoveBook(bookID int) {
	delete(l.books, bookID)
}

func (l *Library) RegisterMember(member models.Member) {
	l.members[member.ID] = member
}

func (l *Library) GetMember(memberID int) (models.Member, bool) {
	m, ok := l.members[memberID]
	return m, ok
}

func (l *Library) BorrowBook(bookID, memberID int) error {
	book, exists := l.books[bookID]
	if !exists {
		return errors.New("book not found")
	}
	if book.Status == "Borrowed" {
		return errors.New("book is already borrowed")
	}
	member, exists := l.members[memberID]
	if !exists {
		return errors.New("member not found")
	}

	book.Status = "Borrowed"
	l.books[bookID] = book

	member.BorrowedBooks = append(member.BorrowedBooks, book)
	l.members[memberID] = member

	return nil
}

func (l *Library) ReturnBook(bookID, memberID int) error {
	book, exists := l.books[bookID]
	if !exists {
		return errors.New("book not found")
	}
	if book.Status == "Available" {
		return errors.New("book is not borrowed")
	}

	member, exists := l.members[memberID]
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
	l.members[memberID] = member

	book.Status = "Available"
	l.books[bookID] = book

	return nil
}

func (l *Library) ListAvailableBooks() []models.Book {
	var available []models.Book
	for _, book := range l.books {
		if book.Status == "Available" {
			available = append(available, book)
		}
	}
	return available
}

func (l *Library) ListBorrowedBooks(memberID int) []models.Book {
	if member, ok := l.members[memberID]; ok {
		return member.BorrowedBooks
	}
	return []models.Book{}
}