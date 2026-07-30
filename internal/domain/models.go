package domain

import "time"

type Delivery struct {
	ID              string    `json:"id"`
	PickupZone      string    `json:"pickup_zone"`
	DropoffZone     string    `json:"dropoff_zone"`
	Priority        string    `json:"priority"`
	WeightKG        float64   `json:"weight_kg"`
	Status          string    `json:"status"`
	AssignedCourier string    `json:"assigned_courier,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type CourierLocation struct {
	CourierID string    `json:"courier_id"`
	Zone      string    `json:"zone"`
	LoadScore float64   `json:"load_score"`
	SpeedKPH  float64   `json:"speed_kph"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DispatchDecision struct {
	DeliveryID   string    `json:"delivery_id"`
	CourierID    string    `json:"courier_id"`
	Score        float64   `json:"score"`
	DecisionAt   time.Time `json:"decision_at"`
	DecisionNote string    `json:"decision_note"`
}
