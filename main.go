package main

import (
	"fmt"

	"github.com/fatih/color"
)

func main() {
	fmt.Println("Проект 'Простая библиотека' запущен.")

	// Используем внешнюю библиотеку123
	color.Blue("Это сообщение синего цвета")

	book := Book{
		ID:       1,
		Title:    "Война и мир",
		Author:   "Лев Толстой",
		IsIssued: false,
	}

	fmt.Printf("Создана книга: '%s'\n", book.Title)
}
