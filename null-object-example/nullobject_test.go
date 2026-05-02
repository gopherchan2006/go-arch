package main

import "testing"

func TestWorker_WithNullLogger(t *testing.T) {
	w := NewWorker(NullLogger{})
	got := w.Process("task-1")
	if got != "done: task-1" {
		t.Fatalf("expected 'done: task-1', got %q", got)
	}
}

func TestWorker_WithConsoleLogger(t *testing.T) {
	w := NewWorker(ConsoleLogger{})
	got := w.Process("task-2")
	if got != "done: task-2" {
		t.Fatalf("expected 'done: task-2', got %q", got)
	}
}

func TestNullLogger_DoesNotPanic(t *testing.T) {
	var l Logger = NullLogger{}
	l.Log("anything")
}
