package main

import (
	"flag"
	"log"
	"net/http"
	"os"
)

func main() {
	portFlag := flag.String("port", "", "listen port (overrides PORT env; default 8080)")
	flag.Parse()

	port := *portFlag
	if port == "" {
		port = os.Getenv("PORT")
	}
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("listening on http://localhost%s (use -port=8081 or set PORT)", addr)
	if err := http.ListenAndServe(addr, newMux()); err != nil {
		log.Fatalf("listen %s: %v — port in use? try: go run . -port=8081", addr, err)
	}
}
