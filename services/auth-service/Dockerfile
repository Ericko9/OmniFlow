# syntax=docker/dockerfile:1

# ==============================================================================
# Stage 1: Go Static Binary Builder (auth-service)
# ==============================================================================
FROM golang:1.22-alpine AS builder

WORKDIR /workspace

# Salin shared packages dan source code auth-service
COPY packages/common-dto ./packages/common-dto
COPY packages/logger ./packages/logger
COPY services/auth-service ./services/auth-service

WORKDIR /workspace/services/auth-service

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/auth-service ./cmd/auth

# ==============================================================================
# Stage 2: Minimal Hardened Runtime Image
# ==============================================================================
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata wget && \
    addgroup -S omniflow && adduser -S omniflow -G omniflow

WORKDIR /app

COPY --from=builder /out/auth-service /app/auth-service
COPY --from=builder /workspace/services/auth-service/migrations /app/migrations
COPY --from=builder /workspace/services/auth-service/api /app/api

USER omniflow

EXPOSE 8081

HEALTHCHECK --interval=15s --timeout=5s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://127.0.0.1:8081/healthz || exit 1

ENTRYPOINT ["/app/auth-service"]
