# Multi-stage build for Harbor Runtime Behavior Profile Scanner

# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" \
    -o /app/harbor-runtime-scanner ./cmd/scanner-adapter

# Runtime stage
FROM alpine:3.18

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1001 -S scanner && \
    adduser -u 1001 -S scanner -G scanner

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/harbor-runtime-scanner .

# Copy configuration files
COPY --from=builder /app/config ./config

# Set ownership
RUN chown -R scanner:scanner /app

# Switch to non-root user
USER scanner

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
ENTRYPOINT ["./harbor-runtime-scanner"]
CMD ["--config", "/app/config/config.yaml"] 