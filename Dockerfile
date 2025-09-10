# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates gcc musl-dev sqlite-dev

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o telegram-expense-bot ./cmd

# Runtime stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates sqlite

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/telegram-expense-bot .

# Copy environment file template
COPY --from=builder /app/.env.example .

# Create data directory
RUN mkdir -p data

# Set permissions
RUN chmod +x telegram-expense-bot

# Expose port (if needed for health checks)
EXPOSE 8080

# Run the application
CMD ["./telegram-expense-bot"]
