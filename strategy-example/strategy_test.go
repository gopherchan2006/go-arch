package main

import (
	"reflect"
	"testing"
)

var input = []int{5, 3, 8, 1, 9, 2}
var want = []int{1, 2, 3, 5, 8, 9}

func TestBubbleSort(t *testing.T) {
	s := NewSorter(BubbleSort{})
	got := s.Sort(input)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BubbleSort: want %v, got %v", want, got)
	}
}

func TestStdSort(t *testing.T) {
	s := NewSorter(StdSort{})
	got := s.Sort(input)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("StdSort: want %v, got %v", want, got)
	}
}

func TestBubbleSort_DoesNotMutateInput(t *testing.T) {
	original := []int{5, 3, 1}
	s := NewSorter(BubbleSort{})
	s.Sort(original)
	if !reflect.DeepEqual(original, []int{5, 3, 1}) {
		t.Fatal("BubbleSort must not mutate input slice")
	}
}

func TestSorter_SwitchStrategy(t *testing.T) {
	s := NewSorter(BubbleSort{})
	r1 := s.Sort(input)
	s.SetStrategy(StdSort{})
	r2 := s.Sort(input)
	if !reflect.DeepEqual(r1, r2) {
		t.Fatalf("both strategies must produce the same result: %v vs %v", r1, r2)
	}
}
