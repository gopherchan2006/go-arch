package hub

import (
	"fmt"
	"time"

	"hubstubexample/internal/domain"
)

type Subscriber interface {
	ID() string
	Inbox() chan<- domain.Message
}

type Hub struct {
	subscribers map[Subscriber]struct{}
	register    chan Subscriber
	unregister  chan Subscriber
	broadcast   chan domain.Message
	stop        chan struct{}
	stopped     chan struct{}
	shutdownDelay time.Duration
}

func New() *Hub {
	return NewWithShutdownDelay(0)
}

// NewWithShutdownDelay is useful for demos/tests where we want
// to visualize asynchronous shutdown behavior.
func NewWithShutdownDelay(delay time.Duration) *Hub {
	return &Hub{
		subscribers: make(map[Subscriber]struct{}),
		register:    make(chan Subscriber),
		unregister:  make(chan Subscriber),
		broadcast:   make(chan domain.Message, 16),
		stop:        make(chan struct{}),
		stopped:     make(chan struct{}),
		shutdownDelay: delay,
	}
}

func (h *Hub) Register(s Subscriber) {
	h.register <- s
}

func (h *Hub) Unregister(s Subscriber) {
	h.unregister <- s
}

func (h *Hub) Broadcast(msg domain.Message) {
	h.broadcast <- msg
}

func (h *Hub) Run() {
	defer close(h.stopped)

	for {
		select {
		case s := <-h.register:
			h.subscribers[s] = struct{}{}
			fmt.Printf("[Hub] connected %s (total: %d)\n", s.ID(), len(h.subscribers))

		case s := <-h.unregister:
			h.detachSubscriber(s)

		case msg := <-h.broadcast:
			h.fanOut(msg)

		case <-h.stop:
			h.shutdown()
			return
		}
	}
}

func (h *Hub) Stop() {
	close(h.stop)
	<-h.stopped
}

func (h *Hub) fanOut(msg domain.Message) {
	for s := range h.subscribers {
		select {
			case s.Inbox() <- msg:
		default:
			fmt.Printf("[Hub] subscriber %s is too slow, disconnecting\n", s.ID())
			h.detachSubscriber(s)
		}
	}
}

func (h *Hub) detachSubscriber(s Subscriber) {
	if _, ok := h.subscribers[s]; !ok {
		return
	}

	delete(h.subscribers, s)
	close(s.Inbox())
	fmt.Printf("[Hub] disconnected %s (total: %d)\n", s.ID(), len(h.subscribers))
}

func (h *Hub) shutdown() {
	fmt.Println("[Hub] shutting down...")
	if h.shutdownDelay > 0 {
		time.Sleep(h.shutdownDelay)
	}
	for s := range h.subscribers {
		delete(h.subscribers, s)
		close(s.Inbox())
	}
}
