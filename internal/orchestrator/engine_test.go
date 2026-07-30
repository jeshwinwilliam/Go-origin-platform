package orchestrator

import (
	"testing"

	"github.com/jeshwinwilliam/Go-origin-platform/internal/domain"
)

func TestAssignmentEnginePrefersMatchingZone(t *testing.T) {
	engine := NewAssignmentEngine()
	delivery := domain.Delivery{
		ID:         "delivery-1",
		PickupZone: "Downtown",
		Priority:   "rush",
		WeightKG:   2,
	}

	decision := engine.Decide(delivery, []domain.CourierLocation{
		{CourierID: "courier-far", Zone: "Airport", LoadScore: 0.1, SpeedKPH: 52},
		{CourierID: "courier-near", Zone: "Downtown", LoadScore: 0.4, SpeedKPH: 38},
	})

	if decision.CourierID != "courier-near" {
		t.Fatalf("expected downtown courier to win, got %s", decision.CourierID)
	}
}
