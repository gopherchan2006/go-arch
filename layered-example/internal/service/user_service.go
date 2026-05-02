package service

import (
	"layeredexample/internal/domain"
	"layeredexample/internal/repository"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(r repository.UserRepository) *UserService {
	return &UserService{repo: r}
}

func (s *UserService) Register(id int, name string) (domain.User, error) {
	u, err := domain.NewUser(id, name)
	if err != nil {
		return domain.User{}, err
	}
	if err := s.repo.Save(u); err != nil {
		return domain.User{}, err
	}
	return u, nil
}

func (s *UserService) GetByID(id int) (domain.User, error) {
	return s.repo.FindByID(id)
}
