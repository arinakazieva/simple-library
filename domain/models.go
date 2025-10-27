package domain

import "fmt"

type Book struct {
	ID       int
	Year     int
	Title    string
	Author   string
	IsIssued bool
	ReaderID int
}

type Reader struct {
	ID        int
	FirstName string
	LastName  string
	IsActive  bool
}

func (r *Reader) String() string {
	return fmt.Sprintf("%s %s (ID: %d)", r.FirstName, r.LastName, r.ID)
}

func (b *Book) String() string {
	status := "в наличии"
	if b.IsIssued {
		status = "выдана"
	}
	return fmt.Sprintf("'%s' by %s (%d) [%s]", b.Title, b.Author, b.Year, status)
}

// возвращает книгу в библиотеку
func (b *Book) ReturnBook() error {
	if !b.IsIssued {
		return fmt.Errorf("книга '%s' и так в библиотеке", b.Title)
	}

	b.IsIssued = false
	b.ReaderID = 0

	return nil
}

// Деактивирует читателя
func (r *Reader) Deactivate() {
	r.IsActive = false
}

// Активирует читателя
func (r *Reader) Activate() {
	r.IsActive = true
}
