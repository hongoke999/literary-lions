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

# Build statically linked binary
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags '-extldflags "-static"' -o literary-lions ./cmd/main.go

# Runtime Stage
FROM alpine:3.18

WORKDIR /app

# Install runtime dependencies and setup data directory
RUN apk add --no-cache sqlite ca-certificates && \
    mkdir -p /app/data && \
    chown -R 1000:1000 /app/data && \
    chmod -R 755 /app/data

# Copy artifacts from builder
COPY --from=builder /app/literary-lions .
COPY --from=builder /app/internal/db/migrations /app/migrations
COPY --from=builder /app/static ./static
COPY --from=builder /app/templates ./templates

EXPOSE 8080

# Health check and startup command
HEALTHCHECK --interval=30s --timeout=3s \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["./literary-lions"]