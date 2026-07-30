package httpgateway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"github.com/jeshwinwilliam/Go-origin-platform/internal/broker"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/domain"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/metrics"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/orchestrator"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/repository"
	"github.com/jeshwinwilliam/Go-origin-platform/internal/stream"
)

type Server struct {
	engine     *gin.Engine
	repository *repository.MemoryRepository
	broker     broker.Broker
	metrics    *metrics.Metrics
	streamHub  *stream.Hub
}

type createDeliveryRequest struct {
	PickupZone  string  `json:"pickup_zone" binding:"required"`
	DropoffZone string  `json:"dropoff_zone" binding:"required"`
	Priority    string  `json:"priority" binding:"required"`
	WeightKG    float64 `json:"weight_kg" binding:"required"`
}

func NewServer(
	registry *prometheus.Registry,
	repository *repository.MemoryRepository,
	broker broker.Broker,
	metrics *metrics.Metrics,
	streamHub *stream.Hub,
	serviceName string,
) *Server {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(otelgin.Middleware(serviceName))

	server := &Server{
		engine:     engine,
		repository: repository,
		broker:     broker,
		metrics:    metrics,
		streamHub:  streamHub,
	}

	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	engine.GET("/metrics", gin.WrapH(promhttp.HandlerFor(registry, promhttp.HandlerOpts{})))
	engine.GET("/v1/deliveries", server.listDeliveries)
	engine.POST("/v1/deliveries", server.createDelivery)
	engine.GET("/v1/stream", server.streamOperations)

	return server
}

func (s *Server) Run(address string) error {
	return s.engine.Run(address)
}

func (s *Server) streamOperations(c *gin.Context) {
	client := s.streamHub.Subscribe()
	defer s.streamHub.Unsubscribe(client)

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")

	c.Stream(func(w io.Writer) bool {
		select {
		case <-c.Request.Context().Done():
			return false
		case message, ok := <-client:
			if !ok {
				return false
			}
			c.SSEvent("dispatch", string(message))
			return true
		}
	})
}

func (s *Server) listDeliveries(c *gin.Context) {
	c.JSON(http.StatusOK, s.repository.ListDeliveries())
}

func (s *Server) createDelivery(c *gin.Context) {
	var request createDeliveryRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	delivery := domain.Delivery{
		ID:          fmt.Sprintf("delivery-%d", time.Now().UnixNano()),
		PickupZone:  request.PickupZone,
		DropoffZone: request.DropoffZone,
		Priority:    request.Priority,
		WeightKG:    request.WeightKG,
		Status:      "queued",
		CreatedAt:   time.Now().UTC(),
	}

	s.repository.SaveDelivery(delivery)
	s.metrics.DeliveriesRequested.Inc()

	payload, err := json.Marshal(delivery)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encode delivery"})
		return
	}

	if err := s.broker.Publish(context.Background(), broker.Message{
		Topic:   orchestrator.TopicDeliveryRequested,
		Key:     delivery.ID,
		Payload: payload,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to publish delivery"})
		return
	}

	c.JSON(http.StatusAccepted, delivery)
}

func AttachStreamForwarder(ctx context.Context, broker broker.Broker, repository *repository.MemoryRepository, streamHub *stream.Hub) error {
	return broker.Subscribe(ctx, orchestrator.TopicDispatchAssigned, func(_ context.Context, message broker.Message) error {
		var decision domain.DispatchDecision
		if err := json.Unmarshal(message.Payload, &decision); err == nil {
			if decision.CourierID != "" && decision.CourierID != "unassigned" {
				repository.UpdateDeliveryAssignment(decision.DeliveryID, decision.CourierID)
			}
		}
		streamHub.Publish(message.Payload)
		return nil
	})
}
