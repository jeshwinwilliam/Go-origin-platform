package metrics

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	DeliveriesRequested prometheus.Counter
	DeliveriesAssigned  prometheus.Counter
	CourierUpdates      prometheus.Counter
}

func New(registry *prometheus.Registry) *Metrics {
	m := &Metrics{
		DeliveriesRequested: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "origin_deliveries_requested_total",
			Help: "Number of delivery requests accepted by the gateway.",
		}),
		DeliveriesAssigned: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "origin_deliveries_assigned_total",
			Help: "Number of deliveries that received a dispatch decision.",
		}),
		CourierUpdates: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "origin_courier_updates_total",
			Help: "Number of courier location updates processed.",
		}),
	}

	registry.MustRegister(m.DeliveriesRequested, m.DeliveriesAssigned, m.CourierUpdates)
	return m
}
