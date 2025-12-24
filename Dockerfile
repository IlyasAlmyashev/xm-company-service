# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy dependency files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server/main.go

# Final stage
FROM alpine:latest

# Install CA certificates for secure connections (if needed)
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary and config from the builder stage
COPY --from=builder /app/server .
COPY --from=builder /app/config.yaml .

# Expose the application port
EXPOSE 8080

# Run the binary
CMD ["./server"]