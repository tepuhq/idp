# Stage 1: Build
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Install deps
COPY go.mod ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
ARG VERSION=v1
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w -X main.version=$VERSION" \
    -o /app/api .

# Stage 2: Runtime
FROM scratch

WORKDIR /app

COPY --from=builder /app/api /app/api

EXPOSE 8080

USER 65532:65532

ENTRYPOINT ["/app/api"]