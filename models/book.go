package models

type BookStatus string

const (
	BookAvailable BookStatus = "Available"
	BookReserved  BookStatus = "Reserved"   
	BookBorrowed  BookStatus = "Borrowed"
)
type Book struct {
	ID     int
	Title  string
	Author string
	Status string 
	ReservedBy *int
}	