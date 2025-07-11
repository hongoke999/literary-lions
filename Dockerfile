# Build Stage (uses Alpine for smaller size + compatibility)
FROM golang:1.23.3-alpine AS builder

WORKDIR /app

# Install build dependencies (SQLite requires gcc)
RUN apk add --no-cache gcc musl-dev

# Copy dependencies first (better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Verify critical directories exist
RUN ls -la /app/templates/ && ls -la /app/internal/db/migrations/

# Build statically linked binary (for Alpine)
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags '-extldflags "-static"' -o literary-lions ./cmd/main.go

# Runtime Stage (Alpine for cross-platform compatibility)
FROM alpine:3.18

WORKDIR /app

# Install runtime dependencies (SQLite)
RUN apk add --no-cache sqlite ca-certificates && \
    mkdir -p /app/data && \
    chmod 777 /app/data

# Copy artifacts from builder
COPY --from=builder /app/literary-lions .
COPY --from=builder /app/internal/db/migrations /app/migrations
COPY --from=builder /app/static ./static
COPY --from=builder /app/templates ./templates

EXPOSE 8080

# Use `exec` form for better signal handling
CMD ["./literary-lions"]