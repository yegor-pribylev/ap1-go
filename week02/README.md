# Week 2: Book Catalog

The catalog uses a slice (`books []Book`) to store books in the exact order they were added, because Go maps do not keep any order. It also uses a map (`byID map[int]int`) to find a book by ID or check for duplicates in one step instead of scanning the whole slice. The map stores only the book's index in the slice rather than a copy of the book, so each book exists in one place and cannot go out of sync. Both fields are unexported and updated together inside `Add`, while `All` returns a copy of the slice so external code cannot break the catalog.
