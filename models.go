package main

// Book представляет книгу в библиотеке
type Book struct {
	ID       int
	Title    string
	Author   string
	IsIssued bool
}

// Reader представляет читателя библиотеки
type Reader struct {
	ID   int
	Name string
}
