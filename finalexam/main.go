package main

import "fmt"

// (a) Define struct Book with Title, Price, and Copies
type Book struct {
	Title  string
	Price  float64
	Copies int
}

// (b) Value receiver: reads fields without modifying the original struct.
// Go passes a copy of the Book value, which is safe and idiomatic for read-only methods.
func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}

// (b) Pointer receiver: needed because ApplyDiscount mutates b.Price.
func (b *Book) ApplyDiscount(percent float64) {
	b.Price = b.Price * (1 - percent/100.0)
}

func main() {
	// (c) Create two Book instances
	book1 := Book{Title: "Programming in Go", Price: 500.0, Copies: 3}
	book2 := Book{Title: "Distributed Systems", Price: 800.0, Copies: 2}

	fmt.Printf("Initial TotalValue of %q: %.2f\n", book1.Title, book1.TotalValue())
	fmt.Printf("Initial TotalValue of %q: %.2f\n", book2.Title, book2.TotalValue())

	// Apply 10% discount to the first book (Go automatically takes &book1)
	book1.ApplyDiscount(10)

	fmt.Printf("After 10%% discount on %q -> Price: %.2f, TotalValue: %.2f\n",
		book1.Title, book1.Price, book1.TotalValue())
}