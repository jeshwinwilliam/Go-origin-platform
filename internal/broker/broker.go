package broker

import "context"

type Message struct {
	Topic   string
	Key     string
	Payload []byte
}

type Handler func(context.Context, Message) error

type Broker interface {
	Publish(context.Context, Message) error
	Subscribe(context.Context, string, Handler) error
}
