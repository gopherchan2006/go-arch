package repository

import (
	"errors"

	"layeredexample/internal/domain"
)

var ErrNotFound = errors.New("repository: user not found")

type UserRepository interface {
	Save(u domain.User) error
	FindByID(id int) (domain.User, error)
}

type MemoryUserRepository struct {
	store map[int]domain.User
}

func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{store: make(map[int]domain.User)}
}

func (r *MemoryUserRepository) Save(u domain.User) error {
	r.store[u.ID] = u
	return nil
}

func (r *MemoryUserRepository) FindByID(id int) (domain.User, error) {
	u, ok := r.store[id]
	if !ok {
		return domain.User{}, ErrNotFound
	}
	return u, nil
}
