package main

import (
	"fmt"

	"portsadaptersexample/internal/adapter"
	"portsadaptersexample/internal/app"
	"portsadaptersexample/internal/domain"
)

func main() {
	repo := adapter.NewMemoryOrderRepo()
	notifier := &adapter.LogNotifier{}
	svc := app.NewOrderService(repo, notifier)

	svc.Place(domain.Order{ID: 1, Item: "widget", Amount: 3})
	svc.Place(domain.Order{ID: 2, Item: "gadget", Amount: 1})

	for _, o := range svc.List() {
		fmt.Printf("order: %+v\n", o)
	}
	fmt.Println("notified:", notifier.Logs)
}
