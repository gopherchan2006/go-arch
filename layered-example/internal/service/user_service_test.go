package service

import (
	"errors"
	"testing"

	"layeredexample/internal/domain"
	"layeredexample/internal/repository"
)

func TestUserService_Register(t *testing.T) {
	svc := NewUserService(repository.NewMemoryUserRepository())
	u, err := svc.Register(1, "Alice")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if u.Name != "Alice" {
		t.Fatalf("expected Alice, got %s", u.Name)
	}
}

func TestUserService_Register_EmptyName(t *testing.T) {
	svc := NewUserService(repository.NewMemoryUserRepository())
	_, err := svc.Register(1, "")
	if !errors.Is(err, domain.ErrEmptyName) {
		t.Fatalf("expected ErrEmptyName, got %v", err)
	}
}

func TestUserService_GetByID(t *testing.T) {
	svc := NewUserService(repository.NewMemoryUserRepository())
	svc.Register(2, "Bob")
	u, err := svc.GetByID(2)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if u.Name != "Bob" {
		t.Fatalf("expected Bob, got %s", u.Name)
	}
}

func TestUserService_GetByID_NotFound(t *testing.T) {
	svc := NewUserService(repository.NewMemoryUserRepository())
	_, err := svc.GetByID(999)
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
