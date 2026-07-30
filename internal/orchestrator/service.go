package orchestrator

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/jeshwinwilliam/Go-origin-platform/internal/broker"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/domain"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/metrics"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/repository"
)

const (
	TopicDeliveryRequested = "delivery.requested"
	TopicDispatchAssigned  = "dispatch.assigned"
	TopicCourierUpdated    = "courier.location.updated"
)

type Service struct {
	logger     *slog.Logger
	broker     broker.Broker
	repository *repository.MemoryRepository
	metrics    *metrics.Metrics
	engine     *AssignmentEngine
	queue      chan domain.Delivery
}

func NewService(
	logger *slog.Logger,
	broker broker.Broker,
	repository *repository.MemoryRepository,
	metrics *metrics.Metrics,
	workerPoolSize int,
) *Service {
	if workerPoolSize < 1 {
		workerPoolSize = 1
	}

	service := &Service{
		logger:     logger,
		broker:     broker,
		repository: repository,
		metrics:    metrics,
		engine:     NewAssignmentEngine(),
		queue:      make(chan domain.Delivery, workerPoolSize*4),
	}

	for worker := 0; worker < workerPoolSize; worker++ {
		go service.runWorker(worker + 1)
	}

	return service
}

func (s *Service) Start(ctx context.Context) error {
	if err := s.broker.Subscribe(ctx, TopicDeliveryRequested, s.handleDeliveryRequested); err != nil {
		return err
	}

	if err := s.broker.Subscribe(ctx, TopicCourierUpdated, s.handleCourierUpdated); err != nil {
		return err
	}

	return nil
}

func (s *Service) handleDeliveryRequested(_ context.Context, message broker.Message) error {
	var delivery domain.Delivery
	if err := json.Unmarshal(message.Payload, &delivery); err != nil {
		return err
	}

	s.repository.SaveDelivery(delivery)
	s.queue <- delivery
	return nil
}

func (s *Service) handleCourierUpdated(_ context.Context, message broker.Message) error {
	var location domain.CourierLocation
	if err := json.Unmarshal(message.Payload, &location); err != nil {
		return err
	}

	s.repository.UpsertCourier(location)
	s.metrics.CourierUpdates.Inc()
	return nil
}

func (s *Service) runWorker(workerID int) {
	for delivery := range s.queue {
		couriers := s.repository.ListCouriers()
		decision := s.engine.Decide(delivery, couriers)

		if decision.CourierID != "unassigned" {
			s.repository.UpdateDeliveryAssignment(delivery.ID, decision.CourierID)
			s.metrics.DeliveriesAssigned.Inc()
		}

		payload, err := json.Marshal(decision)
		if err != nil {
			s.logger.Error("marshal dispatch decision", "worker", workerID, "error", err)
			continue
		}

		if err := s.broker.Publish(context.Background(), broker.Message{
			Topic:   TopicDispatchAssigned,
			Key:     decision.DeliveryID,
			Payload: payload,
		}); err != nil {
			s.logger.Error("publish dispatch decision", "worker", workerID, "error", err)
		}
	}
}
