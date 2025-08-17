# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/server

# Runtime stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/server .

# Copy any static files or templates if needed
COPY --from=builder /app/emails ./emails

# Expose port
EXPOSE 8080

# Set environment variable for port (Cloud Run uses PORT env var)
ENV PORT=8080

# Run the binary
CMD ["./server"]
