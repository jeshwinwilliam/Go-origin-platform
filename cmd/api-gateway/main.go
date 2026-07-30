package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/jeshwinwilliam/Go-origin-platform/internal/broker"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/config"
	httpgateway "github.com/jeshwinwilliam/Go-origin-platform/internal/gateway/http"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/metrics"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/observability"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/repository"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/stream"
)

func main() {
	cfg := config.Load("origin-api-gateway")
	logger := slog.Default()
	ctx := context.Background()

	shutdown, err := observability.SetupTracing(ctx, cfg.ServiceName)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = shutdown(ctx) }()

	registry := prometheus.NewRegistry()
	appMetrics := metrics.New(registry)
	repository := repository.NewMemoryRepository()
	bus, closeBroker, err := broker.New(cfg.BrokerDriver, cfg.RabbitMQURL)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = closeBroker() }()
	streamHub := stream.NewHub()

	if err := httpgateway.AttachStreamForwarder(ctx, bus, repository, streamHub); err != nil {
		log.Fatal(err)
	}

	server := httpgateway.NewServer(registry, repository, bus, appMetrics, streamHub, cfg.ServiceName)
	logger.Info("starting api gateway", "port", cfg.HTTPPort)

	if err := server.Run(fmt.Sprintf(":%s", cfg.HTTPPort)); err != nil {
		log.Fatal(err)
	}
}
