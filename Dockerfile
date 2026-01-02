# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY src/ ./src/

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server ./src/cmd/server/main.go

# Runtime stage
FROM alpine:latest

# Update package index first and retry on failure
RUN apk update && apk --no-cache add ca-certificates tzdata || \
    (sleep 5 && apk update && apk --no-cache add ca-certificates tzdata)

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/bin/server .

# Expose port
EXPOSE 8080

# Run the application
CMD ["./server"]

