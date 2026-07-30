package broker

import (
	"context"
	"sync"
)

type InMemoryBroker struct {
	mu          sync.RWMutex
	subscribers map[string][]Handler
}

func NewInMemoryBroker() *InMemoryBroker {
	return &InMemoryBroker{
		subscribers: make(map[string][]Handler),
	}
}

func (b *InMemoryBroker) Publish(ctx context.Context, message Message) error {
	b.mu.RLock()
	handlers := append([]Handler(nil), b.subscribers[message.Topic]...)
	b.mu.RUnlock()

	for _, handler := range handlers {
		h := handler
		go func() {
			_ = h(ctx, message)
		}()
	}
	return nil
}

func (b *InMemoryBroker) Subscribe(_ context.Context, topic string, handler Handler) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subscribers[topic] = append(b.subscribers[topic], handler)
	return nil
}
