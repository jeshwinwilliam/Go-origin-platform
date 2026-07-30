FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/api-gateway ./cmd/api-gateway && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/orchestrator ./cmd/orchestrator && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/courier-simulator ./cmd/courier-simulator

FROM gcr.io/distroless/base-debian12

COPY --from=builder /bin/api-gateway /bin/api-gateway
COPY --from=builder /bin/orchestrator /bin/orchestrator
COPY --from=builder /bin/courier-simulator /bin/courier-simulator
