package exam

import "fmt"

// Latihan 1:
// Buat struct Book dengan field Title, Author, dan Pages.
// Tambahkan method GetDetails() yang mengembalikan string dengan format
// "Title: [title], Author: [author], Pages: [pages]".

type Book struct {
	Title  string
	Author string
	Pages  int
}

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct {
	radius float64
}

func (c Circle) Area() float64 {

}

func (c Circle) Perimeter() float64 {

}

func (b Book) GetDetails() string {
	return fmt.Sprintf("Title: %s, Author: %s, Pages: %d", b.Title, b.Author, b.Pages)
}

func main() {
	book := Book{
		Title:  "Clean Code",
		Author: "Robert C. Martin",
		Pages:  464,
	}

	fmt.Println(book.GetDetails())
}
