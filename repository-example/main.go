package main

import (
	"errors"
	"fmt"
)

func main() {
	repo := NewMemoryUserRepository()

	repo.Save(User{ID: 1, Name: "Alice", Email: "alice@example.com"})
	repo.Save(User{ID: 2, Name: "Bob", Email: "bob@example.com"})

	u, _ := repo.FindByID(1)
	fmt.Printf("found: %+v\n", u)

	repo.Delete(1)

	_, err := repo.FindByID(1)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("after delete: not found")
	}

	fmt.Printf("all: %+v\n", repo.All())
}
