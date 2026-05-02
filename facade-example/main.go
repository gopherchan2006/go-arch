package main

import (
	"errors"
	"fmt"
)

func main() {
	f := NewOrderFacade()

	cases := []struct {
		user, pass string
		amount     int
	}{
		{"alice", "secret", 250},
		{"bob", "wrong", 100},
		{"carol", "secret", -5},
	}

	for _, c := range cases {
		err := f.PlaceOrder(c.user, c.pass, c.amount)
		switch {
		case err == nil:
			fmt.Printf("user=%s amount=%d -> ok\n", c.user, c.amount)
		case errors.Is(err, ErrAuthFailed):
			fmt.Printf("user=%s amount=%d -> auth failed\n", c.user, c.amount)
		case errors.Is(err, ErrPaymentFailed):
			fmt.Printf("user=%s amount=%d -> payment failed\n", c.user, c.amount)
		}
	}

	fmt.Println("notifications:", f.Notifications())
}
