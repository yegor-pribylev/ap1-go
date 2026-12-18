package catalog

import (
	"errors"
	"strconv"
)

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func (b Book) String() string {
	var text string = "#" + strconv.Itoa(b.ID) + " " + b.Title + " — " + b.Author + " (" + strconv.Itoa(b.Year) + ")"
	return text
}

var ErrDuplicateID error = errors.New("duplicate book ID")
var ErrNotFound error = errors.New("book not found")

type Catalog struct {
	books []Book
	byID  map[int]int
}

func New() *Catalog {
	var c Catalog
	c.byID = make(map[int]int)
	return &c
}

func (c *Catalog) Add(b Book) error {
	var ok bool
	_, ok = c.byID[b.ID]
	if ok {
		return ErrDuplicateID
	}

	c.books = append(c.books, b)
	c.byID[b.ID] = len(c.books) - 1
	return nil
}

func (c *Catalog) FindByID(id int) (Book, error) {
	var index int
	var ok bool
	index, ok = c.byID[id]
	if !ok {
		var empty Book
		return empty, ErrNotFound
	}

	return c.books[index], nil
}

func (c *Catalog) Len() int {
	return len(c.books)
}

func (c *Catalog) All() []Book {
	var out []Book = make([]Book, len(c.books))
	copy(out, c.books)
	return out
}

type Finder interface {
	FindByID(id int) (Book, error)
}

var _ Finder = (*Catalog)(nil)
