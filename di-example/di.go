package main

import "fmt"

type MessageStore interface {
	Store(msg string) error
	All() []string
}

type Notifier interface {
	Notify(msg string)
}

type memoryStore struct {
	messages []string
}

func newMemoryStore() *memoryStore {
	return &memoryStore{}
}

func (s *memoryStore) Store(msg string) error {
	s.messages = append(s.messages, msg)
	return nil
}

func (s *memoryStore) All() []string {
	return s.messages
}

type logNotifier struct {
	prefix string
	logs   []string
}

func newLogNotifier(prefix string) *logNotifier {
	return &logNotifier{prefix: prefix}
}

func (n *logNotifier) Notify(msg string) {
	entry := fmt.Sprintf("%s: %s", n.prefix, msg)
	n.logs = append(n.logs, entry)
}

func (n *logNotifier) Logs() []string {
	return n.logs
}

type MessageService struct {
	store    MessageStore
	notifier Notifier
}

func NewMessageService(store MessageStore, notifier Notifier) *MessageService {
	return &MessageService{store: store, notifier: notifier}
}

func (s *MessageService) Send(msg string) error {
	if err := s.store.Store(msg); err != nil {
		return err
	}
	s.notifier.Notify(msg)
	return nil
}

func Wire() (*MessageService, *logNotifier) {
	store := newMemoryStore()
	notifier := newLogNotifier("[notify]")
	return NewMessageService(store, notifier), notifier
}
