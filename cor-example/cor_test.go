package main

import (
	"errors"
	"testing"
)

func TestChain_ValidationStops(t *testing.T) {
	h := BuildDefaultChain()
	res, err := h.Handle(Request{Amount: 0, Currency: "USD", UserTier: "premium"})
	if err == nil {
		t.Fatal("expected error from validation")
	}
	if !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
	if res.Approved {
		t.Fatal("expected not approved")
	}
}

func TestChain_LimitStopsForBasic(t *testing.T) {
	h := BuildDefaultChain()
	res, err := h.Handle(Request{Amount: 1001, Currency: "USD", UserTier: "basic"})
	if err == nil {
		t.Fatal("expected error from limit handler")
	}
	if !errors.Is(err, ErrBasicLimitExceeded) {
		t.Fatalf("expected ErrBasicLimitExceeded, got %v", err)
	}
	if res.Approved {
		t.Fatal("expected not approved")
	}
}

func TestChain_SuccessThroughAllHandlers(t *testing.T) {
	h := BuildDefaultChain()
	res, err := h.Handle(Request{Amount: 500, Currency: "EUR", UserTier: "basic"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Approved {
		t.Fatalf("expected approved, got %#v", res)
	}
	if res.Message != "approved" {
		t.Fatalf("unexpected message: %q", res.Message)
	}
}
