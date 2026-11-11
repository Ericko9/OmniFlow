#!/usr/bin/env bash
# =============================================================================
# OmniFlow API Gateway Throughput & Latency Benchmark Script
# Supports 'hey', 'wrk', or fallback ApacheBench ('ab').
# =============================================================================
set -e

GATEWAY_URL="${GATEWAY_URL:-http://127.0.0.1:8080/healthz}"
DURATION="${DURATION:-10s}"
CONCURRENCY="${CONCURRENCY:-50}"

echo "⚡ Starting OmniFlow API Gateway Benchmark"
echo "   Target URL  : $GATEWAY_URL"
echo "   Concurrency : $CONCURRENCY"
echo "   Duration    : $DURATION"
echo "------------------------------------------------------------"

if command -v wrk >/dev/null 2>&1; then
    wrk -t4 -c"$CONCURRENCY" -d"$DURATION" "$GATEWAY_URL"
elif command -v hey >/dev/null 2>&1; then
    hey -z "$DURATION" -c "$CONCURRENCY" "$GATEWAY_URL"
elif command -v ab >/dev/null 2>&1; then
    ab -n 5000 -c "$CONCURRENCY" "$GATEWAY_URL"
else
    echo "ℹ️  Tools 'wrk', 'hey', atau 'ab' belum terinstall."
    echo "   Menjalankan Go micro-benchmark bawaan pada gateway-service..."
    (cd services/gateway-service && go test -bench=. -benchmem ./...)
fi
