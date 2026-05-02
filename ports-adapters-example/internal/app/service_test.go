package app

import (
	"testing"

	"portsadaptersexample/internal/adapter"
	"portsadaptersexample/internal/domain"
)

func TestOrderService_PlaceAndGet(t *testing.T) {
	repo := adapter.NewMemoryOrderRepo()
	notifier := &adapter.LogNotifier{}
	svc := NewOrderService(repo, notifier)

	o := domain.Order{ID: 1, Item: "widget", Amount: 3}
	if err := svc.Place(o); err != nil {
		t.Fatalf("Place: %v", err)
	}

	got, err := svc.Get(1)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != o {
		t.Fatalf("expected %+v, got %+v", o, got)
	}
}

func TestOrderService_NotifierCalled(t *testing.T) {
	repo := adapter.NewMemoryOrderRepo()
	notifier := &adapter.LogNotifier{}
	svc := NewOrderService(repo, notifier)

	svc.Place(domain.Order{ID: 2, Item: "gadget", Amount: 1})

	if len(notifier.Logs) != 1 || notifier.Logs[0] != "gadget" {
		t.Fatalf("expected notifier to log 'gadget', got %v", notifier.Logs)
	}
}
