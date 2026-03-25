#!/bin/bash
# Start the full Sensor Fusion Dashboard stack.
# Usage: bash start-all.sh
# Stop:  Ctrl+C (sends SIGINT to all children)

set -e
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

trap 'echo "Shutting down..."; kill $(jobs -p) 2>/dev/null; wait' EXIT INT TERM

echo "=== Starting infra (Kafka + TimescaleDB) ==="
cd infra && docker compose up -d && cd ..
sleep 3

echo "=== Starting simulator ==="
(cd simulator && SCENARIO=demo go run cmd/main.go) &

echo "=== Starting engine ==="
(cd engine && go run cmd/main.go) &

echo "=== Starting API ==="
(cd api && go run cmd/main.go) &

echo "=== Starting dashboard ==="
(cd dashboard && npm run dev) &

echo ""
echo "============================================"
echo "  Sensor Fusion Dashboard — ALL RUNNING"
echo "============================================"
echo "  Dashboard:  http://localhost:3001"
echo "  API:        http://localhost:8080"
echo "  Kafka:      localhost:9092"
echo "  TimescaleDB: localhost:5432"
echo "============================================"
echo "  Press Ctrl+C to stop all services"
echo "============================================"
echo ""

wait
