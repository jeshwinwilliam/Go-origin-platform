# Architecture Notes

## Product idea

Origin is a real-time courier orchestration backend for dense urban deliveries. A merchant submits a delivery request, the platform evaluates nearby courier signals, and the dispatch engine assigns the best courier while broadcasting operational events for dashboards and downstream services.

## Why this is a strong resume project

- It tells a realistic systems story with multiple communication styles.
- It demonstrates distributed systems thinking rather than only endpoint creation.
- It creates space to discuss latency, retries, idempotency, telemetry, and deployment.

## Core patterns

### 1. Hybrid communication

- The API gateway exposes REST for external clients.
- The orchestrator exposes gRPC for low-latency internal coordination.
- The broker handles asynchronous domain events.

### 2. Concurrency model

- Courier simulation uses one goroutine per courier heartbeat lane.
- The event broker fans out to subscribers using non-blocking sends.
- The orchestrator worker pool consumes queued delivery requests concurrently.

### 3. Observability

- HTTP requests are instrumented with Prometheus and OpenTelemetry middleware.
- Business counters track requested and assigned deliveries.
- Tracing bootstrap is ready for stdout today and Jaeger/OTLP exporters later.

### 4. Resilience

- Delivery requests fall back to queued processing if a gRPC round-trip is unavailable.
- Worker pool boundaries make backpressure visible.
- Broker adapters isolate the system from transport-specific concerns.

## Candidate extensions

- Postgres-backed outbox
- Redis courier heat-map cache
- Circuit breaker for broker failures
- Kafka replay topic for analytics consumers
