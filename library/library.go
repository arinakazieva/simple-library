package library

import (
	"fmt"
	"simple-library/domain"
)

type Library struct {
	Books        []*domain.Book
	Readers      []*domain.Reader
	lastBookID   int
	lastReaderID int
}

func New() *Library {
	return &Library{
		Books:        []*domain.Book{},
		Readers:      []*domain.Reader{},
		lastBookID:   0,
		lastReaderID: 0,
	}
}

// создает нового читателя
func (lib *Library) AddReader(firstName, lastName string) (*domain.Reader, error) {
	lib.lastReaderID++
	newReader := &domain.Reader{
		ID:        lib.lastReaderID,
		FirstName: firstName,
		LastName:  lastName,
		IsActive:  true,
	}
	lib.Readers = append(lib.Readers, newReader)
	return newReader, nil
}

// создает новую книгу
func (lib *Library) AddBook(title, author string, year int) (*domain.Book, error) {
	for _, book := range lib.Books {
		if book.Title == title && book.Author == author {
			return nil, fmt.Errorf("книга '%s' автора '%s' уже существует в библиотеке", title, author)
		}
	}

	lib.lastBookID++
	newBook := &domain.Book{
		ID:       lib.lastBookID,
		Title:    title,
		Author:   author,
		Year:     year,
		IsIssued: false,
		ReaderID: 0,
	}
	lib.Books = append(lib.Books, newBook)
	return newBook, nil
}

// находит книгу по ID
func (lib *Library) FindBookByID(id int) (*domain.Book, error) {
	for _, book := range lib.Books {
		if book.ID == id {
			return book, nil
		}
	}
	return nil, fmt.Errorf("книга с ID %d не найдена", id)
}

// находит читателя по ID
func (lib *Library) FindReaderByID(id int) (*domain.Reader, error) {
	for _, reader := range lib.Readers {
		if reader.ID == id {
			return reader, nil
		}
	}
	return nil, fmt.Errorf("читатель с ID %d не найден", id)
}

// выдает книгу читателю
func (lib *Library) IssueBookToReader(bookID int, readerID int) error {
	book, err := lib.FindBookByID(bookID)
	if err != nil {
		return err
	}

	if book.IsIssued {
		return fmt.Errorf("книга '%s' уже выдана", book.Title)
	}

	reader, err := lib.FindReaderByID(readerID)
	if err != nil {
		return err
	}

	if !reader.IsActive {
		return fmt.Errorf("читатель %s не активен", reader)
	}

	book.IsIssued = true
	book.ReaderID = readerID

	return nil
}

// для возврата книги
func (lib *Library) ReturnBook(bookID int) error {
	book, err := lib.FindBookByID(bookID)
	if err != nil {
		return err
	}

	err = book.ReturnBook()
	if err != nil {
		return err
	}

	return nil
}

// возвращает все книги
func (lib *Library) GetAllBooks() []*domain.Book {
	return lib.Books
}

// возвращает всех читателей
func (lib *Library) GetAllReaders() []*domain.Reader {
	return lib.Readers
}
