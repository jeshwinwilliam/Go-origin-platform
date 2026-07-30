package grpcdispatch

import (
	"context"

	"github.com/jeshwinwilliam/Go-origin-platform/internal/orchestrator"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/repository"
)

type Server struct {
	repository *repository.MemoryRepository
	engine     *orchestrator.AssignmentEngine
}

func NewServer(repository *repository.MemoryRepository, engine *orchestrator.AssignmentEngine) *Server {
	return &Server{
		repository: repository,
		engine:     engine,
	}
}

func (s *Server) AssignDelivery(_ context.Context, request *DispatchRequest) (*DispatchResponse, error) {
	deliveries := s.repository.ListDeliveries()
	for _, delivery := range deliveries {
		if delivery.ID != request.DeliveryID {
			continue
		}

		decision := s.engine.Decide(delivery, s.repository.ListCouriers())
		return &DispatchResponse{
			DeliveryID: delivery.ID,
			CourierID:  decision.CourierID,
			Score:      decision.Score,
			Note:       decision.DecisionNote,
		}, nil
	}

	return &DispatchResponse{
		DeliveryID: request.DeliveryID,
		CourierID:  "unknown",
		Score:      0,
		Note:       "delivery not found",
	}, nil
}
