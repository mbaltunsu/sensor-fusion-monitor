# Architecture

## Overview
Sensor Fusion Dashboard is a real-time multi-sensor monitoring system modeled after a simplified military control panel. It follows a pipeline architecture: Sensor Simulator → Event Queue → Processing Engine → DB → API → Dashboard.

## Key Components
- **Sensor Simulator** — generates synthetic GPS, radar, temperature, network, drone telemetry, and signal detection events
- **Event Queue** — Kafka or Redis Streams for reliable message passing between simulator and processing engine
- **Processing Engine** — fuses multi-sensor data, applies Kalman filtering, computes confidence scores, detects anomalies and false positives
- **Database** — TimescaleDB or PostgreSQL for time-series track history and event storage
- **API / WebSocket Server** — Go backend exposing REST + WebSocket endpoints for real-time data push
- **Dashboard** — Next.js/React frontend with live map, alerts, event timeline, and charts

## Patterns
- Event-driven pipeline (producer/consumer via queue)
- Sensor fusion with confidence scoring
- Repository pattern for DB access
- WebSocket pub/sub for real-time UI updates

## Constraints
- No direct DB calls from the frontend — all data goes through the API layer
- Processing engine must be stateless per event where possible
- Kalman filter state is tracked per object ID, not globally
