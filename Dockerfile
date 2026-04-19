# Build stage
FROM golang:1.26.1-alpine AS builder

WORKDIR /app

# Setup build dependencies
RUN apk add --no-cache make git
RUN go install github.com/google/wire/cmd/wire@latest

# Copy go.mod and go.sum first to leverage Docker cache
COPY go.mod ./
# COPY go.sum ./
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Generate DI and build the application
RUN make wire && make build

# Final stage
FROM alpine:3.18

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/bin/halo-go .
# Copy config files
COPY --from=builder /app/configs/ ./configs/

# Expose port
EXPOSE 8090

# Set entrypoint
CMD ["./halo-go"]
