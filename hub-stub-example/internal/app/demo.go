package app

import (
	"time"

	"hubstubexample/internal/client"
	"hubstubexample/internal/domain"
	"hubstubexample/internal/hub"
)

// RunDemo wires the application from separate layers:
// - hub as a coordinator;
// - stub clients as subscribers;
// - message flow as a use case scenario.
func RunDemo() {
	h := hub.New()
	go h.Run()

	done := make(chan string, 3)

	alice := client.NewStub("alice", 8)
	bob := client.NewStub("bob", 8)
	charlie := client.NewStub("charlie", 8)

	go alice.Listen(done)
	go bob.Listen(done)
	go charlie.Listen(done)

	h.Register(alice)
	h.Register(bob)
	h.Register(charlie)

	time.Sleep(200 * time.Millisecond)

	h.Broadcast(domain.Message{From: "alice", Text: "Hello everyone!"})
	h.Broadcast(domain.Message{From: "bob", Text: "Hello, Alice!"})
	h.Broadcast(domain.Message{From: "charlie", Text: "Im here."})

	time.Sleep(250 * time.Millisecond)

	h.Unregister(bob)

	time.Sleep(150 * time.Millisecond)

	h.Broadcast(domain.Message{From: "alice", Text: "Bob out, only active messages."})

	time.Sleep(250 * time.Millisecond)

	h.Stop()

	for i := 0; i < 3; i++ {
		<-done
	}
}

