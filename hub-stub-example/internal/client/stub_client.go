package client

import (
	"fmt"

	"hubstubexample/internal/domain"
)

// StubClient is a stub implementation of a real network client.
// It reads messages from inbox and prints them to stdout.
type StubClient struct {
	id    string
	inbox chan domain.Message
}

// NewStub creates a stub client with a buffered inbox.
func NewStub(id string, inboxSize int) *StubClient {
	if inboxSize <= 0 {
		inboxSize = 8
	}

	return &StubClient{
		id:    id,
		inbox: make(chan domain.Message, inboxSize),
	}
}

// ID returns a human-readable client identifier.
func (c *StubClient) ID() string {
	return c.id
}

// Inbox returns the channel used by hub to push messages.
func (c *StubClient) Inbox() chan<- domain.Message {
	return c.inbox
}

// Listen starts processing incoming client messages.
// When done, it sends the client id to done (if provided).
func (c *StubClient) Listen(done chan<- string) {
	for msg := range c.inbox {
		fmt.Printf("[Client %s] from=%s, text=%q\n", c.id, msg.From, msg.Text)
	}

	if done != nil {
		done <- c.id
	}
}
