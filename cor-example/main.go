package main

import (
	"errors"
	"fmt"
)

func main() {
	chain := BuildDefaultChain()

	samples := []Request{
		{Amount: 0, Currency: "USD", UserTier: "premium"},
		{Amount: 1500, Currency: "USD", UserTier: "basic"},
		{Amount: 500, Currency: "EUR", UserTier: "basic"},
	}

	for i, req := range samples {
		res, err := chain.Handle(req)
		fmt.Printf("case #%d req=%+v\n", i+1, req)
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidAmount):
				fmt.Printf("  -> rejected by ValidationHandler: %v\n\n", err)
			case errors.Is(err, ErrBasicLimitExceeded):
				fmt.Printf("  -> rejected by LimitHandler: %v\n\n", err)
			default:
				fmt.Printf("  -> error: %v\n\n", err)
			}
			continue
		}
		fmt.Printf("  -> success: approved=%v message=%q\n\n", res.Approved, res.Message)
	}
}
