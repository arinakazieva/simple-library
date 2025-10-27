package main

import (
	"fmt"
	"simple-library/domain"
	"simple-library/library"
)

func main() {
	fmt.Println("=== Простая библиотека ===")

	// Создаем библиотеку
	lib := library.New()
	_ = lib // пока не используем, но создаем

	// Создаем читателя
	reader := &domain.Reader{
		ID:        1,
		FirstName: "Иван",
		LastName:  "Иванов",
		IsActive:  true,
	}

	// Создаем книгу
	book := &domain.Book{
		ID:     1,
		Title:  "Война и мир",
		Author: "Лев Толстой",
		Year:   1869,
	}

	book2 := &domain.Book{
		ID:     2,
		Title:  "Преступление и наказание",
		Author: "Федор Достоевский",
		Year:   1866,
	}

	fmt.Println("Книга 1:", book)
	fmt.Println("Книга 2:", book2)
	fmt.Println("Читатель:", reader.FirstName, reader.LastName)

	// Выдаем книгу
	book.IssueBook(reader)
	fmt.Println("После выдачи:", book)

	// Возвращаем книгу
	book.ReturnBook()
	fmt.Println("После возврата:", book)
}
