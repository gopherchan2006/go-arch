package main

import "fmt"

func main() {
	data := []int{5, 3, 8, 1, 9, 2}

	s := NewSorter(BubbleSort{})
	fmt.Println("bubble:", s.Sort(data))

	s.SetStrategy(StdSort{})
	fmt.Println("std:   ", s.Sort(data))
}
