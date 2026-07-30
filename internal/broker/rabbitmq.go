package broker

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQBroker struct {
	connection *amqp.Connection
	channel    *amqp.Channel
}

func NewRabbitMQBroker(url string) (*RabbitMQBroker, error) {
	connection, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	channel, err := connection.Channel()
	if err != nil {
		_ = connection.Close()
		return nil, err
	}

	return &RabbitMQBroker{connection: connection, channel: channel}, nil
}

func (b *RabbitMQBroker) Publish(ctx context.Context, message Message) error {
	err := b.channel.ExchangeDeclare(message.Topic, "fanout", true, false, false, false, nil)
	if err != nil {
		return err
	}

	return b.channel.PublishWithContext(ctx, message.Topic, "", false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        message.Payload,
		MessageId:   message.Key,
	})
}

func (b *RabbitMQBroker) Subscribe(_ context.Context, topic string, handler Handler) error {
	err := b.channel.ExchangeDeclare(topic, "fanout", true, false, false, false, nil)
	if err != nil {
		return err
	}

	queue, err := b.channel.QueueDeclare("", false, true, true, false, nil)
	if err != nil {
		return err
	}

	if err := b.channel.QueueBind(queue.Name, "", topic, false, nil); err != nil {
		return err
	}

	deliveries, err := b.channel.Consume(queue.Name, "", true, false, false, false, nil)
	if err != nil {
		return err
	}

	go func() {
		for delivery := range deliveries {
			_ = handler(context.Background(), Message{
				Topic:   topic,
				Key:     delivery.MessageId,
				Payload: delivery.Body,
			})
		}
	}()

	return nil
}

func (b *RabbitMQBroker) Close() error {
	if b.channel != nil {
		_ = b.channel.Close()
	}
	if b.connection != nil {
		return b.connection.Close()
	}
	return nil
}
