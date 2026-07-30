package repository

import (
	"sync"

	"github.com/jeshwinwilliam/Go-origin-platform/internal/domain"
)

type MemoryRepository struct {
	mu         sync.RWMutex
	deliveries map[string]domain.Delivery
	couriers   map[string]domain.CourierLocation
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		deliveries: make(map[string]domain.Delivery),
		couriers:   make(map[string]domain.CourierLocation),
	}
}

func (r *MemoryRepository) SaveDelivery(delivery domain.Delivery) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deliveries[delivery.ID] = delivery
}

func (r *MemoryRepository) UpdateDeliveryAssignment(deliveryID string, courierID string) (domain.Delivery, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delivery, ok := r.deliveries[deliveryID]
	if !ok {
		return domain.Delivery{}, false
	}

	delivery.Status = "assigned"
	delivery.AssignedCourier = courierID
	r.deliveries[deliveryID] = delivery
	return delivery, true
}

func (r *MemoryRepository) ListDeliveries() []domain.Delivery {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]domain.Delivery, 0, len(r.deliveries))
	for _, item := range r.deliveries {
		items = append(items, item)
	}
	return items
}

func (r *MemoryRepository) UpsertCourier(location domain.CourierLocation) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.couriers[location.CourierID] = location
}

func (r *MemoryRepository) ListCouriers() []domain.CourierLocation {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]domain.CourierLocation, 0, len(r.couriers))
	for _, item := range r.couriers {
		items = append(items, item)
	}
	return items
}
