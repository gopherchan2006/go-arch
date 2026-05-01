package main

import (
	"context"
	"sync"
)

// Bus is an in-memory pub/sub fan-out bus: one published message is copied
// to every subscriber on that topic via a dedicated channel per subscriber.
//
// Fan-out vs fan-in:
//   - Fan-out: one producer → many consumers (this bus: Publish → N channels).
//   - Fan-in: many producers → one consumer (e.g. merge N channels into one with select).
//
// Closing channels and races:
//   - Only the owner of a channel should close it. Here the bus owns subscriber
//     channels; subscribers only read. Closing from one goroutine while another
//     sends without synchronization causes panics — avoided by handling all sends
//     in the bus loop and closing only when unsubscribing or shutting down.
//
// WebSocket broadcast vs this bus:
//   - A slow WS client usually should not force closing everyone else's connection.
//     Typical pattern: per-client send buffer, drop/skip slow clients, or disconnect
//     only that client — not "close the shared fan-out channel" for all.

const defaultSubBuffer = 16

type publishCmd struct {
	topic string
	data  []byte
}

type subscribeCmd struct {
	topic string
	// ch is created by the bus; delivered to client as receive-only.
	reply chan<- subscribeReply
}
 
type subscribeReply struct {
	ch    <-chan []byte
	unsub func()
}

type unsubCmd struct {
	topic string
	id    uint64
}

// Bus coordinates subscriptions and publishing on a single goroutine.
type Bus struct {
	ctx    context.Context
	cancel context.CancelFunc

	publishCh chan publishCmd
	subscribeCh chan subscribeCmd
	unsubCh   chan unsubCmd

	runDone chan struct{}
}

// NewBus starts the bus. Stop by cancelling ctx or calling Close.
// After shutdown, Publish becomes a no-op; Subscribe returns (nil, nil).
func NewBus(ctx context.Context) *Bus {
	ctx, cancel := context.WithCancel(ctx)
	b := &Bus{
		ctx:         ctx,
		cancel:      cancel,
		publishCh:   make(chan publishCmd),
		subscribeCh: make(chan subscribeCmd),
		unsubCh:     make(chan unsubCmd),
		runDone:     make(chan struct{}),
	}
	go b.loop()
	return b
}

// Close releases resources and closes all subscriber channels.
func (b *Bus) Close() {
	b.cancel()
	<-b.runDone
}

// Publish sends a copy of msg to all subscribers of topic.
// It does not block indefinitely if the bus is stopped.
func (b *Bus) Publish(topic string, msg []byte) {
	payload := append([]byte(nil), msg...)
	select {
	case b.publishCh <- publishCmd{topic: topic, data: payload}:
	case <-b.ctx.Done():
	}
}

// Subscribe returns a receive-only channel of messages for topic and an Unsubscribe
// function. Unsubscribe closes the delivery channel.
// If the bus is already stopped, returns (nil, nil).
func (b *Bus) Subscribe(topic string) (<-chan []byte, func()) {
	reply := make(chan subscribeReply, 1)
	select {
	case b.subscribeCh <- subscribeCmd{topic: topic, reply: reply}:
	case <-b.ctx.Done():
		return nil, nil
	}
	select {
	case r := <-reply:
		return r.ch, r.unsub
	case <-b.ctx.Done():
		return nil, nil
	}
}

func (b *Bus) loop() {
	defer close(b.runDone)

	// topic -> id -> delivery channel (owned by bus)
	topics := make(map[string]map[uint64]chan []byte)
	var nextID uint64

	for {
		select {
		case <-b.ctx.Done():
			b.shutdown(topics)
			return

		case cmd := <-b.publishCh:
			b.fanOut(topics, cmd.topic, cmd.data)

		case cmd := <-b.subscribeCh:
			if cmd.reply == nil {
				continue
			}
			nextID++
			id := nextID
			ch := make(chan []byte, defaultSubBuffer)
			if topics[cmd.topic] == nil {
				topics[cmd.topic] = make(map[uint64]chan []byte)
			}
			topics[cmd.topic][id] = ch

			topic := cmd.topic
			unsub := sync.OnceFunc(func() {
				select {
				case b.unsubCh <- unsubCmd{topic: topic, id: id}:
				case <-b.ctx.Done():
				}
			})

			select {
			case cmd.reply <- subscribeReply{ch: ch, unsub: unsub}:
			case <-b.ctx.Done():
				delete(topics[cmd.topic], id)
				close(ch)
				b.shutdown(topics)
				return
			}

		case cmd := <-b.unsubCh:
			if m, ok := topics[cmd.topic]; ok {
				if ch, ok := m[cmd.id]; ok {
					delete(m, cmd.id)
					close(ch)
				}
				if len(m) == 0 {
					delete(topics, cmd.topic)
				}
			}
		}
	}
}

func (b *Bus) fanOut(topics map[string]map[uint64]chan []byte, topic string, data []byte) {
	subs, ok := topics[topic]
	if !ok {
		return
	}
	for _, ch := range subs {
		// Each subscriber gets its own copy so callers can reuse buffers
		// and subscribers do not share mutable backing arrays.
		msg := append([]byte(nil), data...)
		select {
		case ch <- msg:
		default:
			// Drop if consumer is too slow (WS-style backpressure alternative:
			// disconnect only this client — here we drop one message).
			_ = msg
		}
	}
}

func (b *Bus) shutdown(topics map[string]map[uint64]chan []byte) {
	for _, subs := range topics {
		for _, ch := range subs {
			close(ch)
		}
	}
	for t := range topics {
		delete(topics, t)
	}
}
