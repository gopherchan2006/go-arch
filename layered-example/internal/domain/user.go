package domain

import "errors"

var ErrEmptyName = errors.New("domain: name must not be empty")

type User struct {
	ID   int
	Name string
}

func NewUser(id int, name string) (User, error) {
	if name == "" {
		return User{}, ErrEmptyName
	}
	return User{ID: id, Name: name}, nil
}
