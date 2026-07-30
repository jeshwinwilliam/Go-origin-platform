# Go Origin Platform

Go Origin Platform is a production-style distributed real-time microservices backend for urban courier orchestration. It is intentionally designed as a recruiter-facing portfolio project that demonstrates Go concurrency, event-driven communication, observability, and cloud-native deployment patterns without collapsing into a generic CRUD sample.

## What makes this project stand out

- **Distinct product idea**: real-time courier dispatch for hyperlocal deliveries
- **Microservice topology**: REST ingress, gRPC dispatch coordination, async event streams, and simulation workers
- **Concurrency-first Go**: goroutines, channels, worker pools, and non-blocking fan-out
- **Event-driven architecture**: broker abstraction with in-memory development mode and RabbitMQ production adapter
- **Observability**: Prometheus metrics, OpenTelemetry tracing hooks, structured health endpoints
- **Deployment story**: Docker Compose for local development and Kubernetes manifests for cluster deployment

## Architecture

```text
+----------------+         HTTP/JSON          +-----------------------+
|  API Gateway   | -------------------------> | Delivery Intake API   |
+----------------+                            +-----------------------+
        |                                                |
        | publishes delivery.requested                   |
        v                                                v
+----------------+         gRPC              +-----------------------+
| Event Broker   | ----------------------->  | Dispatch Orchestrator |
| In-memory/RMQ  |                           | Assignment Engine     |
+----------------+                           +-----------------------+
        ^                                                |
        | courier.location.updated                       | publishes dispatch.assigned
        |                                                v
+---------------------+                          +----------------------+
| Courier Simulator   |                          | Live Operations Feed |
| goroutines/channels |                          | SSE dashboard stream |
+---------------------+                          +----------------------+
```

More detail lives in [docs/architecture.md](/Users/jeshwinwilliam/Documents/Playground/Go-origin-platform/docs/architecture.md).

## Services

- `cmd/api-gateway`: Gin HTTP API, readiness endpoints, metrics endpoint, and SSE live feed
- `cmd/orchestrator`: gRPC dispatch service plus asynchronous event consumer
- `cmd/courier-simulator`: real-time courier movement publisher built with goroutines and channels

## Technical highlights

- REST ingestion with Gin
- gRPC service for dispatch assignment
- Event-driven broker abstraction with RabbitMQ adapter
- Prometheus instrumentation
- OpenTelemetry tracer bootstrap
- Worker pool for async orchestration
- In-memory repository for fast local demoability
- Docker and Kubernetes assets

## Quick start

### Run locally

```bash
docker run -d --name origin-rabbitmq -p 5672:5672 rabbitmq:3-management
make run-gateway
make run-orchestrator
make run-simulator
```

### Run with Docker Compose

```bash
docker compose -f deployments/docker-compose.yml up --build
```

## Example flows

### Create a delivery

```bash
curl -X POST http://localhost:8080/v1/deliveries \
  -H "Content-Type: application/json" \
  -d '{
    "pickup_zone":"Downtown",
    "dropoff_zone":"Riverwalk",
    "priority":"rush",
    "weight_kg":2.4
  }'
```

### Watch the live operations stream

```bash
curl http://localhost:8080/v1/stream
```

## Repo layout

```text
cmd/
  api-gateway/
  orchestrator/
  courier-simulator/
internal/
  broker/
  config/
  domain/
  gateway/
  metrics/
  observability/
  orchestrator/
  repository/
  stream/
  transport/grpcdispatch/
deployments/
  kubernetes/
docs/
```

## Recruiter talking points

- Built a distributed backend in Go instead of a monolithic CRUD demo
- Used synchronous and asynchronous communication patterns together
- Modeled real-time coordination with goroutines and channels
- Added metrics and tracing hooks that mirror production systems
- Included infrastructure artifacts for local and containerized deployment

## Next upgrades

- Persist outbox events in Postgres
- Add Redis for courier availability caching
- Swap in Kafka for higher throughput event replay
- Stream traces to Jaeger and metrics to Grafana
