package main

import (
	"errors"
	"testing"
)

func TestFacade_PlaceOrder_Success(t *testing.T) {
	f := NewOrderFacade()
	if err := f.PlaceOrder("alice", "secret", 100); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(f.Notifications()) != 1 {
		t.Fatalf("expected 1 notification, got %d", len(f.Notifications()))
	}
}

func TestFacade_PlaceOrder_AuthFailed(t *testing.T) {
	f := NewOrderFacade()
	err := f.PlaceOrder("alice", "wrong", 100)
	if !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("expected ErrAuthFailed, got %v", err)
	}
	if len(f.Notifications()) != 0 {
		t.Fatal("expected no notifications after auth failure")
	}
}

func TestFacade_PlaceOrder_PaymentFailed(t *testing.T) {
	f := NewOrderFacade()
	err := f.PlaceOrder("alice", "secret", -1)
	if !errors.Is(err, ErrPaymentFailed) {
		t.Fatalf("expected ErrPaymentFailed, got %v", err)
	}
	if len(f.Notifications()) != 0 {
		t.Fatal("expected no notifications after payment failure")
	}
}
