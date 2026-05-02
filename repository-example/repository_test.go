package main

import (
	"errors"
	"testing"
)

func TestRepository_SaveAndFind(t *testing.T) {
	r := NewMemoryUserRepository()
	u := User{ID: 1, Name: "Alice", Email: "alice@example.com"}
	if err := r.Save(u); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := r.FindByID(1)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got != u {
		t.Fatalf("expected %+v, got %+v", u, got)
	}
}

func TestRepository_FindByID_NotFound(t *testing.T) {
	r := NewMemoryUserRepository()
	_, err := r.FindByID(99)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRepository_Delete(t *testing.T) {
	r := NewMemoryUserRepository()
	u := User{ID: 2, Name: "Bob", Email: "bob@example.com"}
	r.Save(u)
	if err := r.Delete(2); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	_, err := r.FindByID(2)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestRepository_Delete_NotFound(t *testing.T) {
	r := NewMemoryUserRepository()
	if err := r.Delete(42); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRepository_All(t *testing.T) {
	r := NewMemoryUserRepository()
	r.Save(User{ID: 1, Name: "Alice"})
	r.Save(User{ID: 2, Name: "Bob"})
	all := r.All()
	if len(all) != 2 {
		t.Fatalf("expected 2 users, got %d", len(all))
	}
}
