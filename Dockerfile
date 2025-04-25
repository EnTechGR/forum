# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache gcc musl-dev

# Set working directory
WORKDIR /app

# Copy go.mod and go.sum
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build API and web binaries
RUN CGO_ENABLED=1 go build -o /app/bin/api ./cmd/api
RUN CGO_ENABLED=1 go build -o /app/bin/web ./cmd/web

# Final stage for API
FROM alpine:latest AS api

# Install necessary packages
RUN apk --no-cache add ca-certificates tzdata sqlite

# Set working directory
WORKDIR /app

# Copy binaries from builder
COPY --from=builder /app/bin/api /app/api
COPY --from=builder /app/internal/api/database /app/database
COPY --from=builder /app/.env /app/.env

# Create volume for database
VOLUME /app/database

# Expose API port
EXPOSE 8080

# Run the API server
CMD ["/app/api"]

# Final stage for Web
FROM alpine:latest AS web

# Install necessary packages
RUN apk --no-cache add ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/bin/web /app/web
COPY --from=builder /app/internal/web/templates /app/internal/web/templates
COPY --from=builder /app/internal/web/static /app/internal/web/static
COPY --from=builder /app/.env /app/.env

# Expose web port
EXPOSE 3001

# Run the web server
CMD ["/app/web"]