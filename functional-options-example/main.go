package main

import (
	"fmt"
	"time"
)

func main() {
	s1 := NewServer()
	fmt.Printf("default  host=%s port=%d timeout=%s maxConn=%d\n",
		s1.Host(), s1.Port(), s1.Timeout(), s1.MaxConn())

	s2 := NewServer(
		WithHost("0.0.0.0"),
		WithPort(9090),
		WithTimeout(10*time.Second),
		WithMaxConn(200),
	)
	fmt.Printf("custom   host=%s port=%d timeout=%s maxConn=%d\n",
		s2.Host(), s2.Port(), s2.Timeout(), s2.MaxConn())
}
