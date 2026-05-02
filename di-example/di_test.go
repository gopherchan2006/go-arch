package main

import "testing"

type captureNotifier struct {
	received []string
}

func (n *captureNotifier) Notify(msg string) {
	n.received = append(n.received, msg)
}

func TestMessageService_Send(t *testing.T) {
	store := newMemoryStore()
	notifier := &captureNotifier{}
	svc := NewMessageService(store, notifier)

	if err := svc.Send("hello"); err != nil {
		t.Fatalf("Send: %v", err)
	}

	all := store.All()
	if len(all) != 1 || all[0] != "hello" {
		t.Fatalf("expected store to contain 'hello', got %v", all)
	}
	if len(notifier.received) != 1 || notifier.received[0] != "hello" {
		t.Fatalf("expected notifier to receive 'hello', got %v", notifier.received)
	}
}

func TestMessageService_MultiSend(t *testing.T) {
	store := newMemoryStore()
	notifier := &captureNotifier{}
	svc := NewMessageService(store, notifier)

	svc.Send("a")
	svc.Send("b")
	svc.Send("c")

	if len(store.All()) != 3 {
		t.Fatalf("expected 3 stored, got %d", len(store.All()))
	}
	if len(notifier.received) != 3 {
		t.Fatalf("expected 3 notifications, got %d", len(notifier.received))
	}
}

func TestWire_ReturnsWiredService(t *testing.T) {
	svc, notifier := Wire()
	svc.Send("wired")
	logs := notifier.Logs()
	if len(logs) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(logs))
	}
}
