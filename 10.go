package main

import "fmt"

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
	Issued bool
}

type Library struct {
	Books []Book
}

func (l *Library) AddBook(title string, author string, year int) {
	book := Book{
		ID:     len(l.Books) + 1,
		Title:  title,
		Author: author,
		Year:   year,
		Issued: false,
	}
	l.Books = append(l.Books, book)
}

func (l *Library) FindByAuthor(author string) []Book {
	var result []Book
	for _, book := range l.Books {
		if book.Author == author {
			result = append(result, book)
		}
	}
	return result
}

func (l *Library) FindByTitle(title string) []Book {
	var result []Book
	for _, book := range l.Books {
		if book.Title == title {
			result = append(result, book)
		}
	}
	return result
}

func (l *Library) IssueBook(id int) bool {
	for i := range l.Books {
		if l.Books[i].ID == id && !l.Books[i].Issued {
			l.Books[i].Issued = true
			return true
		}
	}
	return false
}

func (l *Library) ReturnBook(id int) bool {
	for i := range l.Books {
		if l.Books[i].ID == id && l.Books[i].Issued {
			l.Books[i].Issued = false
			return true
		}
	}
	return false
}

func main() {
	library := Library{}

	library.AddBook("Преступление и наказание", "Достоевский", 1866)
	library.AddBook("Война и мир", "Толстой", 1869)
	library.AddBook("Анна Каренина", "Толстой", 1877)

	dostoevskyBooks := library.FindByAuthor("Достоевский")
	fmt.Println("Книги Достоевского:")
	for _, book := range dostoevskyBooks {
		fmt.Printf("- %s (%d)\n", book.Title, book.Year)
	}

	library.IssueBook(1)
	library.IssueBook(2)

	fmt.Println("\nСостояние книг:")
	for _, book := range library.Books {
		status := "в наличии"
		if book.Issued {
			status = "выдана"
		}
		fmt.Printf("%d. %s - %s [%s]\n", book.ID, book.Title, book.Author, status)
	}

	library.ReturnBook(1)

	fmt.Println("\nПосле возврата:")
	for _, book := range library.Books {
		status := "в наличии"
		if book.Issued {
			status = "выдана"
		}
		fmt.Printf("%d. %s - %s [%s]\n", book.ID, book.Title, book.Author, status)
	}
}
