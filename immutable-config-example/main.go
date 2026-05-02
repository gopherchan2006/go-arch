package main

import "fmt"

func main() {
	cfg := DefaultConfig()
	srv := NewServer(cfg)

	cfg.Port = 9999

	fmt.Printf("caller cfg port : %d\n", cfg.Port)
	fmt.Printf("server cfg port : %d\n", srv.Config().Port)
	fmt.Printf("server addr     : %s\n", srv.Addr())
}
