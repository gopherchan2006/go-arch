package main

import (
	"testing"
	"time"
)

func TestNewServer_Defaults(t *testing.T) {
	s := NewServer()
	if s.Host() != "localhost" {
		t.Fatalf("expected localhost, got %s", s.Host())
	}
	if s.Port() != 8080 {
		t.Fatalf("expected 8080, got %d", s.Port())
	}
	if s.Timeout() != 30*time.Second {
		t.Fatalf("expected 30s, got %s", s.Timeout())
	}
	if s.MaxConn() != 100 {
		t.Fatalf("expected 100, got %d", s.MaxConn())
	}
}

func TestNewServer_WithOptions(t *testing.T) {
	s := NewServer(
		WithHost("0.0.0.0"),
		WithPort(9090),
		WithTimeout(5*time.Second),
		WithMaxConn(50),
	)
	if s.Host() != "0.0.0.0" {
		t.Fatalf("expected 0.0.0.0, got %s", s.Host())
	}
	if s.Port() != 9090 {
		t.Fatalf("expected 9090, got %d", s.Port())
	}
	if s.Timeout() != 5*time.Second {
		t.Fatalf("expected 5s, got %s", s.Timeout())
	}
	if s.MaxConn() != 50 {
		t.Fatalf("expected 50, got %d", s.MaxConn())
	}
}

func TestNewServer_PartialOptions(t *testing.T) {
	s := NewServer(WithPort(7777))
	if s.Port() != 7777 {
		t.Fatalf("expected 7777, got %d", s.Port())
	}
	if s.Host() != "localhost" {
		t.Fatalf("expected default host, got %s", s.Host())
	}
}
