package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	fmt.Println("server starting on :8080")
	if err := run(ctx, ":8080"); err != nil {
		fmt.Println("server error:", err)
		return
	}
	fmt.Println("server stopped gracefully")
}
