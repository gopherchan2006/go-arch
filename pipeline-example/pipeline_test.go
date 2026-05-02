package main

import (
	"errors"
	"testing"
)

func TestPipeline_Run(t *testing.T) {
	p := NewPipeline(StageTrimSpace, StageToUpper)
	got, err := p.Run("  hello world  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "HELLO WORLD" {
		t.Fatalf("expected HELLO WORLD, got %q", got)
	}
}

func TestPipeline_StopsOnError(t *testing.T) {
	p := NewPipeline(StageValidate, StageToUpper)
	_, err := p.Run("   ")
	if !errors.Is(err, ErrEmptyInput) {
		t.Fatalf("expected ErrEmptyInput, got %v", err)
	}
}

func TestPipeline_Replace(t *testing.T) {
	p := NewPipeline(StageTrimSpace, StageReplace("world", "Go"))
	got, err := p.Run("hello world")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "hello Go" {
		t.Fatalf("expected 'hello Go', got %q", got)
	}
}

func TestPipeline_Empty(t *testing.T) {
	p := NewPipeline()
	got, err := p.Run("unchanged")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "unchanged" {
		t.Fatalf("expected unchanged, got %q", got)
	}
}
