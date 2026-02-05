# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Copy dependency files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
# -ldflags="-s -w" reduces binary size by removing debug info
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o auth-api ./cmd/api/main.go

# Final stage
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/auth-api /app/auth-api

# Expose the port defined in the application (default 8080)
EXPOSE 8080

# Environment variables (can be overridden)
ENV PORT=8080

# Command to run the application
ENTRYPOINT ["/app/auth-api"]
