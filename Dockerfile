# Build Stage
FROM golang:1.23.3-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev

# Copy dependencies first
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Verify critical paths
RUN ls -la /app/internal/db/ && \
    ls -la /app/internal/db/migrations/

# Build statically linked binary
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags '-extldflags "-static"' -o literary-lions ./cmd/main.go

# Runtime Stage
FROM alpine:3.18

WORKDIR /app

# Install runtime dependencies and setup directories
RUN apk add --no-cache sqlite ca-certificates && \
    mkdir -p /app/data && \
    mkdir -p /app/internal/db/migrations && \
    chown -R 1000:1000 /app && \
    chmod -R 755 /app

# Copy artifacts from builder
COPY --from=builder /app/literary-lions .
COPY --from=builder /app/internal/db/migrations /app/internal/db/migrations
COPY --from=builder /app/static ./static
COPY --from=builder /app/templates ./templates

# Copy .env file explicitly
COPY .env .

EXPOSE 8080

CMD ["./literary-lions"]