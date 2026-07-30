package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"

	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"

	"github.com/jeshwinwilliam/Go-origin-platform/internal/broker"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/config"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/metrics"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/observability"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/orchestrator"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/repository"
	grpcdispatch "github.com/jeshwinwilliam/Go-origin-platform/internal/transport/grpcdispatch"
)

func main() {
	cfg := config.Load("origin-orchestrator")
	ctx := context.Background()
	logger := slog.Default()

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

	service := orchestrator.NewService(logger, bus, repository, appMetrics, cfg.WorkerPoolSize)
	if err := service.Start(ctx); err != nil {
		log.Fatal(err)
	}

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.GRPCPort))
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer(grpc.ForceServerCodec(grpcdispatch.JSONCodec{}))
	grpcdispatch.RegisterDispatchServiceServer(server, grpcdispatch.NewServer(repository, orchestrator.NewAssignmentEngine()))

	logger.Info("starting orchestrator", "grpc_port", cfg.GRPCPort, "workers", cfg.WorkerPoolSize)
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
