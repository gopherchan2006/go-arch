package main

import "errors"

var ErrNotFound = errors.New("repo: record not found")

type User struct {
	ID    int
	Name  string
	Email string
}

type UserRepository interface {
	Save(u User) error
	FindByID(id int) (User, error)
	Delete(id int) error
	All() []User
}

type memoryUserRepo struct {
	store map[int]User
}

func NewMemoryUserRepository() UserRepository {
	return &memoryUserRepo{store: make(map[int]User)}
}

func (r *memoryUserRepo) Save(u User) error {
	r.store[u.ID] = u
	return nil
}

func (r *memoryUserRepo) FindByID(id int) (User, error) {
	u, ok := r.store[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (r *memoryUserRepo) Delete(id int) error {
	if _, ok := r.store[id]; !ok {
		return ErrNotFound
	}
	delete(r.store, id)
	return nil
}

func (r *memoryUserRepo) All() []User {
	users := make([]User, 0, len(r.store))
	for _, u := range r.store {
		users = append(users, u)
	}
	return users
}
