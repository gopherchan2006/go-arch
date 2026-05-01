package main

import (
	"bytes"
	"context"
	"testing"
	"time"
)

func TestTwoSubscribersReceiveOneMessage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	b := NewBus(ctx)
	t.Cleanup(func() { b.Close() })

	ch1, unsub1 := b.Subscribe("alerts")
	ch2, unsub2 := b.Subscribe("alerts")
	if ch1 == nil || ch2 == nil || unsub1 == nil || unsub2 == nil {
		t.Fatal("expected non-nil channel and unsubscribe func")
	}
	defer unsub1()
	defer unsub2()

	want := []byte("ping")
	b.Publish("alerts", want)

	select {
	case got1 := <-ch1:
		if !bytes.Equal(got1, want) {
			t.Fatalf("subscriber 1: got %q want %q", got1, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("subscriber 1: timeout waiting for message")
	}

	select {
	case got2 := <-ch2:
		if !bytes.Equal(got2, want) {
			t.Fatalf("subscriber 2: got %q want %q", got2, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("subscriber 2: timeout waiting for message")
	}
}

func TestGracefulShutdownContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	b := NewBus(ctx)

	ch, unsub := b.Subscribe("t")
	if ch == nil {
		t.Fatal("nil channel")
	}
	unsub()

	cancel()
	b.Close()

	_, ok := <-ch
	if ok {
		t.Fatal("expected channel closed after unsubscribe and shutdown")
	}
}
