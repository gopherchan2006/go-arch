package main

import (
	"errors"
	"strings"
)

var (
	ErrNegativeAmount      = errors.New("vo: amount must be non-negative")
	ErrEmptyCurrency       = errors.New("vo: currency must not be empty")
	ErrCurrencyMismatch    = errors.New("vo: currencies do not match")
	ErrInvalidEmail        = errors.New("vo: invalid email address")
)

type Money struct {
	amount   int
	currency string
}

func NewMoney(amount int, currency string) (Money, error) {
	if amount < 0 {
		return Money{}, ErrNegativeAmount
	}
	if currency == "" {
		return Money{}, ErrEmptyCurrency
	}
	return Money{amount: amount, currency: strings.ToUpper(currency)}, nil
}

func (m Money) Amount() int      { return m.amount }
func (m Money) Currency() string { return m.currency }

func (m Money) Equal(other Money) bool {
	return m.amount == other.amount && m.currency == other.currency
}

func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{amount: m.amount + other.amount, currency: m.currency}, nil
}

type Email struct {
	value string
}

func NewEmail(s string) (Email, error) {
	parts := strings.Split(s, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" || !strings.Contains(parts[1], ".") {
		return Email{}, ErrInvalidEmail
	}
	return Email{value: strings.ToLower(s)}, nil
}

func (e Email) String() string         { return e.value }
func (e Email) Equal(other Email) bool { return e.value == other.value }
