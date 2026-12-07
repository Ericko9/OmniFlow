# syntax=docker/dockerfile:1

# ==============================================================================
# Stage 1: Go Static Binary Builder (gateway-service)
# ==============================================================================
FROM golang:1.22-alpine AS builder

WORKDIR /workspace

# Salin shared packages yang dibutuhkan oleh gateway-service via replace directive
COPY packages/common-dto ./packages/common-dto
COPY packages/logger ./packages/logger
COPY services/gateway-service ./services/gateway-service

WORKDIR /workspace/services/gateway-service

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/gateway-service ./cmd/gateway

# ==============================================================================
# Stage 2: Minimal Hardened Runtime Image
# ==============================================================================
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata wget && \
    addgroup -S omniflow && adduser -S omniflow -G omniflow

WORKDIR /app

COPY --from=builder /out/gateway-service /app/gateway-service

USER omniflow

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=5s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["/app/gateway-service"]
