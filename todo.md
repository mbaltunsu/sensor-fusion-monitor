# Sensor Fusion Dashboard — Task Tracker

## Phase 1: Foundation

- [x] Task 1: Project Scaffold + Git + Docker Compose
  - .gitignore, docker-compose.yml (Kafka + Zookeeper + TimescaleDB), init.sql, go.mod, todo.md, done.md
- [x] Task 2: Sensor Event Schema + Go Types
  - Define common event envelope, GPS/radar/temperature/drone/signal/network structs in Go
- [x] Task 3: GPS Sensor Generator
  - simulator/sensors/gps.go; GenerateGPS() with LA coords, random walk, math/rand/v2; 7/7 tests pass
- [x] Task 4: Kafka Producer Client
  - simulator/kafka/producer.go; Producer with Writer interface, segmentio/kafka-go; 4/4 tests pass
- [ ] Task 5 (next): Kafka Consumer + DB Writer
  - Go service that consumes Kafka events, persists raw events to TimescaleDB sensor_events table

## Phase 2: Processing Engine

- [ ] Task 5: Kalman Filter Implementation
  - Go package implementing a 2D/3D Kalman filter for position tracking per object ID
- [ ] Task 6: Sensor Fusion Engine
  - Fuse multi-sensor readings into fused_tracks; compute confidence scores; write to DB
- [ ] Task 7: Anomaly Detection
  - Detect anomalous readings (sudden jumps, signal loss, spoofing indicators); generate alerts
- [ ] Task 8: False Positive Reduction
  - Implement confidence thresholds and correlation logic to suppress low-confidence tracks

## Phase 3: API + WebSocket Server

- [ ] Task 9: Go HTTP Server Scaffold
  - Set up Go HTTP server with routing (net/http or Fiber/Echo); health check endpoint
- [ ] Task 10: REST Endpoints — Tracks + Events
  - GET /tracks, GET /tracks/:id/history, GET /events with filtering and pagination
- [ ] Task 11: REST Endpoints — Alerts
  - GET /alerts, POST /alerts/:id/acknowledge; severity filtering
- [ ] Task 12: WebSocket Server
  - Real-time push of fused_tracks, new alerts, and sensor events to connected clients
- [ ] Task 13: CORS + Auth Middleware
  - CORS headers for dashboard origin; optional JWT or API key middleware

## Phase 4: Frontend Dashboard

- [ ] Task 14: Next.js Project Scaffold
  - Initialize Next.js 14+ app in dashboard/; configure TypeScript, Tailwind, ESLint
- [ ] Task 15: Design System + Layout Shell
  - Implement defense-grade color palette, typography, sidebar nav, top bar — no data yet
- [ ] Task 16: Live Map Component
  - Mapbox GL JS or Leaflet map; render fused_tracks as markers; real-time position updates via WebSocket
- [ ] Task 17: Alert Panel + Event Timeline
  - Right-side panel showing active alerts by severity; scrollable event timeline below map
- [ ] Task 18: Sensor Charts
  - Recharts or D3 charts for confidence over time, event rate per sensor type, track count
- [ ] Task 19: WebSocket Client + State Management
  - Connect to Go WebSocket; update map, alerts, timeline, and charts in real time

## Phase 5: Polish + Portfolio

- [ ] Task 20: End-to-End Integration Test
  - Spin up full stack; verify simulator → Kafka → engine → DB → API → dashboard pipeline
- [ ] Task 21: Docker Compose Full Stack
  - Add Go backend and Next.js frontend services to docker-compose.yml; single `docker compose up`
- [ ] Task 22: README + Architecture Diagram
  - Write README with setup instructions; include architecture diagram (Mermaid or image)
- [ ] Task 23: Performance + Load Test
  - Simulate high-frequency sensor events; verify latency and throughput targets
- [ ] Task 24: Deployment + CI
  - GitHub Actions CI pipeline; optional deployment to cloud (Fly.io, Railway, or VPS)
