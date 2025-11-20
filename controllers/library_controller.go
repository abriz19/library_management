package controllers

import (
	"bufio"
	"fmt"
	"library_management/models"
	"library_management/services"
	"os"
	"strconv"
	"strings"
)

type LibraryController struct {
	library services.LibraryManager
	scanner *bufio.Scanner
}

func NewLibraryController(lib services.LibraryManager) *LibraryController {
	return &LibraryController{
		library: lib,
		scanner: bufio.NewScanner(os.Stdin),
	}
}

func (c *LibraryController) readLine(prompt string) string {
	fmt.Print(prompt)
	c.scanner.Scan()
	return strings.TrimSpace(c.scanner.Text())
}

func (c *LibraryController) readInt(prompt string) int {
	for {
		input := c.readLine(prompt)
		if num, err := strconv.Atoi(input); err == nil {
			return num
		}
		fmt.Println("Please enter a valid number.")
	}
}

func (c *LibraryController) Start() {
	c.library.RegisterMember(models.Member{ID: 1, Name: "Abreham"})

	for {
		fmt.Println("\n Welcome to our Library Management System! 😊")
		fmt.Println("1. Add Book")
		fmt.Println("2. Remove Book")
		fmt.Println("3. Register Member")
		fmt.Println("4. Borrow Book")
		fmt.Println("5. Return Book")
		fmt.Println("6. List Available Books")
		fmt.Println("7. List Borrowed Books (by Member ID)")
		fmt.Println("8. Reserve Book")
		fmt.Println("9. Exit")

		choice := c.readInt("Choose an option: ")

		switch choice {
		case 1:
			c.addBook()
		case 2:
			c.removeBook()
		case 3:
			c.registerMember()
		case 4:
			c.borrowBook()
		case 5:
			c.returnBook()
		case 6:
			c.listAvailableBooks()
		case 7:
			c.listBorrowedBooks()
		case 8:
			c.reserveBook()
		case 9:
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option. Try again.")
		}
	}
}

func (c *LibraryController) addBook() {
	id := c.readInt("Enter Book ID: ")
	title := c.readLine("Enter Book Title: ")
	author := c.readLine("Enter Author: ")
	c.library.AddBook(models.Book{
		ID:     id,
		Title:  title,
		Author: author,
	})
	fmt.Println("Book added successfully!")
}

func (c *LibraryController) removeBook() {
	id := c.readInt("Enter Book ID to remove: ")
	c.library.RemoveBook(id)
	fmt.Println("Book removed (if existed).")
}

func (c *LibraryController) registerMember() {
	id := c.readInt("Enter Member ID: ")
	name := c.readLine("Enter Member Name: ")
	c.library.RegisterMember(models.Member{
		ID:   id,
		Name: name,
	})
	fmt.Println("Member registered successfully!")
}

func (c *LibraryController) borrowBook() {
	bookID := c.readInt("Enter Book ID: ")
	memberID := c.readInt("Enter Member ID: ")
	if err := c.library.BorrowBook(bookID, memberID); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Println("Book borrowed successfully!")
	}
}

func (c *LibraryController) returnBook() {
	bookID := c.readInt("Enter Book ID: ")
	memberID := c.readInt("Enter Member ID: ")
	if err := c.library.ReturnBook(bookID, memberID); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Println("Book returned successfully!")
	}
}

func (c *LibraryController) listAvailableBooks() {
	books := c.library.ListAvailableBooks()
	if len(books) == 0 {
		fmt.Println("No available books found.")
		return
	}
	fmt.Println("\nAvailable Books:")
	for _, b := range books {
		fmt.Printf("ID: %d | Title: %s | Author: %s\n", b.ID, b.Title, b.Author)
	}
}

func (c *LibraryController) listBorrowedBooks() {
	memberID := c.readInt("Enter Member ID: ")
	_, Exists := c.library.GetMember(memberID)
	if !Exists {
		fmt.Println("Member not found.")
		return
	}
	books := c.library.ListBorrowedBooks(memberID)
	if len(books) == 0 {
		fmt.Println("No borrowed books found for this member.")
		return
	}
	fmt.Printf("\nBooks borrowed by Member %d:\n", memberID)
	for _, b := range books {
		fmt.Printf("ID: %d | Title: %s | Author: %s\n", b.ID, b.Title, b.Author)
	}
}

func (c *LibraryController) reserveBook() {
	bookID := c.readInt("Enter Book ID to reserve: ")
	memberID := c.readInt("Enter your Member ID: ")

	fmt.Println("Sending reservation request...")
	if err := c.library.ReserveBook(bookID, memberID); err != nil {
		fmt.Printf("Reservation failed: %v\n", err)
	} else {
		fmt.Println("✓ Book RESERVED! You have 5 seconds to borrow it (Menu → Borrow Reserved Book)")
	}
}