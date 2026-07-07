package main

import "fmt"

type Book struct {
	Author          string
	Title           string
	ID              int
	Available_Status bool
}


func (b *Book) BorrowBook() bool {
	if b.Available_Status { 
		b.Available_Status = false 
		return true
	}
	return false
}

func main() {
	book := Book{
		Author:           "Mark Zuckerberg",
		Title:            "Make Money in 5 Ways",
		ID:               1,
		Available_Status: true,
	}

	// 1. Try to borrow the book
	success := book.BorrowBook()

	
	if success {
		fmt.Printf("Successfully borrowed: '%s' by %s\n", book.Title, book.Author)
	} else {
		fmt.Printf("Sorry, '%s' is currently unavailable.\n", book.Title)
	}
}
