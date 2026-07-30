APP_NAME=go-origin-platform

.PHONY: tidy test run-gateway run-orchestrator run-simulator

tidy:
	go mod tidy

test:
	go test ./...

run-gateway:
	go run ./cmd/api-gateway

run-orchestrator:
	go run ./cmd/orchestrator

run-simulator:
	go run ./cmd/courier-simulator
