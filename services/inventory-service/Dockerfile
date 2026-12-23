# syntax=docker/dockerfile:1

# ==============================================================================
# Stage 1: Go Static Binary Builder (inventory-service)
# ==============================================================================
FROM golang:1.22-alpine AS builder

WORKDIR /workspace

COPY packages/common-dto ./packages/common-dto
COPY packages/logger ./packages/logger
COPY services/inventory-service ./services/inventory-service

WORKDIR /workspace/services/inventory-service

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/inventory-service ./cmd/inventory

# ==============================================================================
# Stage 2: Minimal Hardened Runtime Image
# ==============================================================================
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata wget && \
    addgroup -S omniflow && adduser -S omniflow -G omniflow

WORKDIR /app

COPY --from=builder /out/inventory-service /app/inventory-service
COPY --from=builder /workspace/services/inventory-service/migrations /app/migrations
COPY --from=builder /workspace/services/inventory-service/api /app/api

USER omniflow

EXPOSE 8082

HEALTHCHECK --interval=15s --timeout=5s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://127.0.0.1:8082/healthz || exit 1

ENTRYPOINT ["/app/inventory-service"]
