package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	b := NewBus(ctx)
	defer b.Close()

	ch1, unsub1 := b.Subscribe("alerts")
	ch2, unsub2 := b.Subscribe("alerts")
	defer unsub1()
	defer unsub2()

	b.Publish("alerts", []byte("hello from publisher"))

	waitAndPrint := func(name string, ch <-chan []byte) {
		select {
		case msg, ok := <-ch:
			if !ok {
				fmt.Printf("%s: channel closed\n", name)
				return
			}
			fmt.Printf("%s received: %s\n", name, string(msg))
		case <-time.After(2 * time.Second):
			fmt.Printf("%s: timeout waiting for message\n", name)
		}
	}

	waitAndPrint("subscriber-1", ch1)
	waitAndPrint("subscriber-2", ch2)
}
