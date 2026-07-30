package config

import (
	"os"
	"strconv"
)

type Config struct {
	HTTPPort        string
	GRPCPort        string
	ServiceName     string
	BrokerDriver    string
	RabbitMQURL     string
	WorkerPoolSize  int
	SimulationDelay int
}

func Load(serviceName string) Config {
	return Config{
		HTTPPort:        env("HTTP_PORT", "8080"),
		GRPCPort:        env("GRPC_PORT", "9090"),
		ServiceName:     serviceName,
		BrokerDriver:    env("BROKER_DRIVER", "rabbitmq"),
		RabbitMQURL:     env("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		WorkerPoolSize:  envInt("WORKER_POOL_SIZE", 4),
		SimulationDelay: envInt("SIMULATION_DELAY_MS", 800),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
