package main

import "fmt"

func main() {
	svc, notifier := Wire()

	svc.Send("hello")
	svc.Send("world")

	fmt.Println("notifier logs:")
	for _, l := range notifier.Logs() {
		fmt.Println(" ", l)
	}
}
