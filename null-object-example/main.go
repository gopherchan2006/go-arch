package main

import "fmt"

func main() {
	verbose := NewWorker(ConsoleLogger{})
	fmt.Println("--- with console logger ---")
	verbose.Process("build")

	silent := NewWorker(NullLogger{})
	fmt.Println("--- with null logger ---")
	result := silent.Process("deploy")
	fmt.Println("result:", result)
}
