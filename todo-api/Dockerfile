# -------------------------------------------------------------
# Stage 1: Build the Go binary
# -------------------------------------------------------------
FROM golang:alpine AS builder

WORKDIR /app

# Install git and SSL certificates
RUN apk add --no-cache git ca-certificates

# Cache dependencies before copying source code
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and migrations
COPY . .

# Build a statically linked binary (CGO_ENABLED=0 disables C dependencies)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o todo-server main.go

# -------------------------------------------------------------
# Stage 2: Minimal Runtime Image
# -------------------------------------------------------------
FROM alpine:latest

WORKDIR /app

# Import CA certificates from builder stage
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the compiled binary from the builder stage
COPY --from=builder /app/todo-server .

# Expose server port
EXPOSE 8080

# Run the binary
ENTRYPOINT ["./todo-server"]