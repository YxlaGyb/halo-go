# syntax=docker/dockerfile:1
# Build stage - Frontend
FROM node:22-bookworm AS ui-builder

WORKDIR /app/ui

# Install pnpm
RUN npm install -g pnpm

# Copy dependency files first (cached until lockfile or package.json changes)
COPY ui/package.json ui/pnpm-lock.yaml ui/pnpm-workspace.yaml ui/.npmrc ./
# Copy workspace packages (needed for pnpm install to resolve workspace references)
COPY ui/packages/ ./packages/

# Remove patches reference from package.json and install dependencies
RUN --mount=type=cache,target=/root/.local/share/pnpm/store \
    node -e 'const fs = require("fs"); const pkg = JSON.parse(fs.readFileSync("package.json", "utf8")); if (pkg.pnpm && pkg.pnpm.patchedDependencies) { delete pkg.pnpm.patchedDependencies; } fs.writeFileSync("package.json", JSON.stringify(pkg, null, 2));' && \
    CI=true pnpm install --no-frozen-lockfile

# Copy all UI source files
COPY ui/ ./

# Build packages (cached separately from main UI build)
RUN pnpm run build:packages
# Build the main UI
RUN pnpm run build

# Build stage - Wire (separate stage so it's cached by Docker layer cache)
FROM golang:1.26.2-bookworm AS wire-builder
RUN go install github.com/google/wire/cmd/wire@latest

# Build stage - Backend
FROM golang:1.26.2-bookworm AS builder

WORKDIR /app

# Setup build dependencies (with apt cache)
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt,sharing=locked \
    apt-get update && apt-get install -y --no-install-recommends \
    make git gcc g++ libc6-dev \
    && rm -rf /var/lib/apt/lists/*

# Copy pre-built wire from wire-builder stage (avoids recompiling on every source change)
COPY --from=wire-builder /go/bin/wire /usr/local/bin/wire

# Copy go.mod and go.sum first to leverage Docker cache
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy the rest of the application source code
COPY . .

# Copy tantivy library from local system
COPY ./lib/libtantivy_go.a /tmp/tantivy-lib/libtantivy_go.a

# Generate DI (separate layer for caching)
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_LDFLAGS="-L/tmp/tantivy-lib" wire gen ./internal/di

# Build the application (separate layer for caching)
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_LDFLAGS="-L/tmp/tantivy-lib" go build -o bin/halo-go cmd/server/main.go

# Final stage
FROM debian:12-slim

WORKDIR /app

# Install runtime dependencies (with apt cache)
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt,sharing=locked \
    apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    tzdata \
    && rm -rf /var/lib/apt/lists/*

# Create data directory
RUN mkdir -p /app/data /app/configs

# Copy the binary from the builder stage
COPY --from=builder /app/bin/halo-go .
# Copy config files
COPY --from=builder /app/configs/ ./configs/
# Copy templates
COPY --from=builder /app/internal/templates/ ./internal/templates/
# Copy UI files from UI builder stage
COPY --from=ui-builder /app/ui/build/dist/ui/ ./ui/build/dist/ui/

# Expose port
EXPOSE 8090

# Set entrypoint
CMD ["./halo-go"]
