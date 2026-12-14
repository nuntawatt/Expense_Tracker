# Build Stage
FROM golang:1.26.2-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

# Download dependencies first for better caching
COPY go.mod go.sum ./

RUN go mod download

# Copy source code
COPY . .

# Build application
RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath \
    -ldflags="-s -w" \
    -o /app/server ./cmd/server

# Runtime Stage
FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup

# Copy binary from builder
COPY --from=builder /app/server /app/server

RUN chown appuser:appgroup /app/server

USER appuser

EXPOSE 8080

CMD ["/app/server"]
