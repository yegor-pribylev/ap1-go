package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func show(f catalog.Finder, id int) {
	var b catalog.Book
	var err error
	b, err = f.FindByID(id)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	var b catalog.Book = catalog.Book{
		ID:     id,
		Title:  "Test Book",
		Author: "Nobody",
		Year:   2000,
	}
	return b, nil
}

func main() {
	var c *catalog.Catalog = catalog.New()

	var books = []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 1, Title: "Duplicate Book", Author: "Someone", Year: 2020},
	}

	var i int
	for i = 0; i < len(books); i++ {
		var err error = c.Add(books[i])
		if err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("books in catalog:", c.Len())

	var all []catalog.Book = c.All()
	for i = 0; i < len(all); i++ {
		fmt.Println(i+1, all[i])
	}

	show(c, 2)
	show(c, 42)

	var err error
	_, err = c.FindByID(42)
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	var fake fakeFinder
	show(fake, 7)
}
