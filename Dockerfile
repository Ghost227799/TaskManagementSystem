# Build stage
FROM golang:1.21-alpine AS builder

# Install git for go modules
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go.mod and go.sum first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the API server
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api-server ./cmd/api

# Build the worker
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o worker ./cmd/worker

# Production stage - API
FROM alpine:latest AS production-api

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/api-server .
COPY --from=builder /app/config.yaml .

EXPOSE 8080

CMD ["./api-server"]

# Production stage - Worker
FROM alpine:latest AS production-worker

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/worker .

EXPOSE 8080

CMD ["./worker"]
