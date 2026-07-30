package broker

import "strings"

func New(driver string, rabbitURL string) (Broker, func() error, error) {
	if strings.EqualFold(driver, "rabbitmq") {
		rabbit, err := NewRabbitMQBroker(rabbitURL)
		if err != nil {
			return nil, nil, err
		}
		return rabbit, rabbit.Close, nil
	}

	return NewInMemoryBroker(), func() error { return nil }, nil
}
