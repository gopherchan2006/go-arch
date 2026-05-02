package main

import "sort"

type SortStrategy interface {
	Sort(data []int) []int
}

type BubbleSort struct{}

func (BubbleSort) Sort(data []int) []int {
	out := make([]int, len(data))
	copy(out, data)
	n := len(out)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if out[j] > out[j+1] {
				out[j], out[j+1] = out[j+1], out[j]
			}
		}
	}
	return out
}

type StdSort struct{}

func (StdSort) Sort(data []int) []int {
	out := make([]int, len(data))
	copy(out, data)
	sort.Ints(out)
	return out
}

type Sorter struct {
	strategy SortStrategy
}

func NewSorter(s SortStrategy) *Sorter {
	return &Sorter{strategy: s}
}

func (s *Sorter) SetStrategy(st SortStrategy) {
	s.strategy = st
}

func (s *Sorter) Sort(data []int) []int {
	return s.strategy.Sort(data)
}
