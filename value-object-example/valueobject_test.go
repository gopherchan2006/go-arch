package main

import (
	"errors"
	"testing"
)

func TestMoney_Valid(t *testing.T) {
	m, err := NewMoney(100, "usd")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Amount() != 100 {
		t.Fatalf("expected 100, got %d", m.Amount())
	}
	if m.Currency() != "USD" {
		t.Fatalf("expected USD, got %s", m.Currency())
	}
}

func TestMoney_NegativeAmount(t *testing.T) {
	_, err := NewMoney(-1, "USD")
	if !errors.Is(err, ErrNegativeAmount) {
		t.Fatalf("expected ErrNegativeAmount, got %v", err)
	}
}

func TestMoney_Add_SameCurrency(t *testing.T) {
	a, _ := NewMoney(100, "USD")
	b, _ := NewMoney(50, "USD")
	sum, err := a.Add(b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sum.Amount() != 150 {
		t.Fatalf("expected 150, got %d", sum.Amount())
	}
}

func TestMoney_Add_CurrencyMismatch(t *testing.T) {
	a, _ := NewMoney(100, "USD")
	b, _ := NewMoney(50, "EUR")
	_, err := a.Add(b)
	if !errors.Is(err, ErrCurrencyMismatch) {
		t.Fatalf("expected ErrCurrencyMismatch, got %v", err)
	}
}

func TestMoney_Equal(t *testing.T) {
	a, _ := NewMoney(100, "USD")
	b, _ := NewMoney(100, "usd")
	if !a.Equal(b) {
		t.Fatal("expected equal")
	}
}

func TestEmail_Valid(t *testing.T) {
	e, err := NewEmail("User@Example.COM")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if e.String() != "user@example.com" {
		t.Fatalf("expected lower-cased, got %s", e.String())
	}
}

func TestEmail_Invalid(t *testing.T) {
	cases := []string{"notanemail", "@nodomain", "no@", "no-at-sign"}
	for _, c := range cases {
		if _, err := NewEmail(c); !errors.Is(err, ErrInvalidEmail) {
			t.Fatalf("case %q: expected ErrInvalidEmail, got %v", c, err)
		}
	}
}
