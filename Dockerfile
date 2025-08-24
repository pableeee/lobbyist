FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum
COPY go.mod ./
COPY go.sum ./
RUN go mod download

# Copy the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/lobbyist ./cmd/lobbyist

# Create a minimal image
FROM alpine:latest

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/bin/lobbyist /app/lobbyist

# Set environment variables
ENV REDIS_ADDRESS=redis:6379
ENV REDIS_PASSWORD=
ENV REDIS_DB=0

# Expose ports if necessary
# EXPOSE 8080

# Run the application
CMD ["/app/lobbyist"]
