package main

import (
	"errors"
	"fmt"
)

func main() {
	p := NewPipeline(
		StageValidate,
		StageTrimSpace,
		StageReplace("world", "Go"),
		StageToUpper,
	)

	cases := []string{
		"  hello world  ",
		"   ",
	}

	for _, input := range cases {
		result, err := p.Run(input)
		if err != nil {
			switch {
			case errors.Is(err, ErrEmptyInput):
				fmt.Printf("input=%q -> empty input error\n", input)
			default:
				fmt.Printf("input=%q -> error: %v\n", input, err)
			}
			continue
		}
		fmt.Printf("input=%q -> %q\n", input, result)
	}
}
