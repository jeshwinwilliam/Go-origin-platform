package main

import (
	"context"
	"encoding/json"
	"log"
	"log/slog"
	"math/rand"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/jeshwinwilliam/Go-origin-platform/internal/broker"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/config"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/domain"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/metrics"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/observability"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/orchestrator"
)

var zones = []string{"Downtown", "Riverwalk", "Midtown", "Warehouse", "University", "Airport"}

func main() {
	cfg := config.Load("origin-courier-simulator")
	ctx := context.Background()
	logger := slog.Default()

	shutdown, err := observability.SetupTracing(ctx, cfg.ServiceName)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = shutdown(ctx) }()

	registry := prometheus.NewRegistry()
	appMetrics := metrics.New(registry)
	bus, closeBroker, err := broker.New(cfg.BrokerDriver, cfg.RabbitMQURL)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = closeBroker() }()

	lanes := []string{"courier-aurora", "courier-comet", "courier-lumen", "courier-ripple"}
	for _, courierID := range lanes {
		go publishCourierLane(ctx, bus, appMetrics, logger, courierID, time.Duration(cfg.SimulationDelay)*time.Millisecond)
	}

	logger.Info("courier simulator running", "couriers", len(lanes))
	select {}
}

func publishCourierLane(ctx context.Context, eventBroker broker.Broker, metrics *metrics.Metrics, logger *slog.Logger, courierID string, delay time.Duration) {
	ticker := time.NewTicker(delay)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			location := domain.CourierLocation{
				CourierID: courierID,
				Zone:      zones[rand.Intn(len(zones))],
				LoadScore: rand.Float64(),
				SpeedKPH:  20 + rand.Float64()*35,
				UpdatedAt: time.Now().UTC(),
			}

			payload, err := json.Marshal(location)
			if err != nil {
				logger.Error("encode courier update", "courier", courierID, "error", err)
				continue
			}

			if err := eventBroker.Publish(ctx, broker.Message{
				Topic:   orchestrator.TopicCourierUpdated,
				Key:     courierID,
				Payload: payload,
			}); err != nil {
				logger.Error("publish courier update", "courier", courierID, "error", err)
				continue
			}

			metrics.CourierUpdates.Inc()
		}
	}
}
