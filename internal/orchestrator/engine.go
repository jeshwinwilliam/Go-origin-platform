package orchestrator

import (
	"math"
	"sort"
	"strings"
	"time"

	"github.com/jeshwinwilliam/Go-origin-platform/internal/domain"
)

type AssignmentEngine struct{}

func NewAssignmentEngine() *AssignmentEngine {
	return &AssignmentEngine{}
}

func (e *AssignmentEngine) Decide(delivery domain.Delivery, couriers []domain.CourierLocation) domain.DispatchDecision {
	if len(couriers) == 0 {
		return domain.DispatchDecision{
			DeliveryID:   delivery.ID,
			CourierID:    "unassigned",
			Score:        0,
			DecisionAt:   time.Now().UTC(),
			DecisionNote: "no active couriers available",
		}
	}

	ranked := append([]domain.CourierLocation(nil), couriers...)
	sort.SliceStable(ranked, func(i, j int) bool {
		return scoreCourier(delivery, ranked[i]) > scoreCourier(delivery, ranked[j])
	})

	best := ranked[0]
	score := scoreCourier(delivery, best)
	return domain.DispatchDecision{
		DeliveryID:   delivery.ID,
		CourierID:    best.CourierID,
		Score:        score,
		DecisionAt:   time.Now().UTC(),
		DecisionNote: "assigned based on zone affinity, load, and current speed",
	}
}

func scoreCourier(delivery domain.Delivery, courier domain.CourierLocation) float64 {
	zoneBoost := 0.0
	if strings.EqualFold(delivery.PickupZone, courier.Zone) {
		zoneBoost = 35
	}

	priorityBoost := 10.0
	if strings.EqualFold(delivery.Priority, "rush") {
		priorityBoost = 18
	}

	loadPenalty := courier.LoadScore * 22
	speedBoost := math.Min(courier.SpeedKPH, 60) * 0.8
	weightPenalty := delivery.WeightKG * 1.5

	return zoneBoost + priorityBoost + speedBoost - loadPenalty - weightPenalty
}
