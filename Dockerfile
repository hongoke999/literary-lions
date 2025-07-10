# Build Stage
FROM golang:1.23.3 AS builder

WORKDIR /app

# Enable CGO for SQLite
ENV CGO_ENABLED=1

# Install build dependencies
RUN apt-get update && apt-get install -y gcc g++

# Copy and download dependencies first (for caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code (including migrations)
COPY . .

# Verify migrations exist
RUN ls -la /app/internal/db/migrations/

# Build
RUN go build -o literary-lions ./cmd/main.go

# Runtime Stage
FROM debian:stable-slim

WORKDIR /app

# Install runtime dependencies
RUN apt-get update && \
    apt-get install -y sqlite3 ca-certificates && \
    rm -rf /var/lib/apt/lists/*

# Create data directory
RUN mkdir -p /app/data && chmod 777 /app/data

# Copy binaries and assets
COPY --from=builder /app/literary-lions .
COPY --from=builder /app/internal/db/migrations /app/migrations
COPY --from=builder /app/static ./static
COPY --from=builder /app/templates ./templates

EXPOSE 8080

CMD ["./literary-lions"]