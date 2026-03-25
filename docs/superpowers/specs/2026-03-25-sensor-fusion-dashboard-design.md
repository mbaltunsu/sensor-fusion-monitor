# Sensor Fusion Dashboard — Design Spec
**Date:** 2026-03-25
**Status:** Approved
**Author:** Brainstorming session

---

## 1. Overview

A defense-grade, real-time sensor fusion command dashboard built as a portfolio project targeting defense/government contractor roles. The system simulates multi-sensor data (GPS, Radar, Drone, Network, Thermal), fuses it through a processing pipeline, and visualizes it on a 3D Cesium globe with a military terminal UI.

**Goal:** Demonstrate end-to-end systems engineering — real-time pipeline, signal processing, and polished defense-grade UI — in one cohesive portfolio project.

---

## 2. Architecture

### Pipeline

```
Simulator (Go) → Kafka [sensor.raw] → Engine (Go) ──► TimescaleDB
                                           │               │
                                           ▼               │
                                  Kafka [sensor.fused]     │
                                           │               │
                                           ▼               ▼
                                      API Server (Go) ◄────┘
                                      (subscribes to sensor.fused for real-time push;
                                       queries TimescaleDB for historical REST endpoints)
                                           │
                                           ▼ WebSocket + REST
                                      Dashboard (Next.js 16)
```

**Engine output:** The engine writes every fused track to **both** TimescaleDB (persistence + historical queries) and publishes to Kafka topic `sensor.fused` (real-time push). The API server subscribes to `sensor.fused` to get immediate updates and broadcasts them over WebSocket to connected dashboard clients. The API also queries TimescaleDB directly to serve REST endpoints for historical data. This means the API has **no Kafka consumer for `sensor.raw`** — it only subscribes to `sensor.fused`.

### Kafka Topics

| Topic | Producer | Consumer | Content |
|---|---|---|---|
| `sensor.raw` | simulator | engine | Raw `SensorEvent` JSON |
| `sensor.fused` | engine | api | Fused `Track` + `Alert` JSON |

### Monorepo Structure

```
sensor_fusion_dashboard/
├── simulator/          # Go — synthetic sensor event generator
│   ├── cmd/main.go
│   ├── sensors/        # GPS, Radar, Drone, Network, Thermal generators
│   └── kafka/          # Kafka producer client
├── engine/             # Go — fusion processing engine
│   ├── cmd/main.go
│   ├── consumer/       # Kafka consumer (topic: sensor.raw)
│   ├── fusion/         # Kalman filter, confidence scoring, track merging
│   ├── anomaly/        # False positive filtering, anomaly detection
│   └── store/          # TimescaleDB writes + Kafka producer (topic: sensor.fused)
├── api/                # Go — REST + WebSocket server
│   ├── cmd/main.go
│   ├── handlers/       # HTTP route handlers
│   ├── ws/             # WebSocket hub + broadcaster
│   └── db/             # TimescaleDB query layer
├── dashboard/          # Next.js 16 LTS — App Router
│   ├── app/
│   ├── components/
│   │   ├── map/        # Cesium globe + track markers + overlays
│   │   ├── panels/     # Sidebar, right panel, alert feed
│   │   └── timeline/   # Event timeline bar
│   └── hooks/          # useWebSocket, useTracks, useAlerts
├── infra/
│   └── docker-compose.yml  # Kafka + Zookeeper + TimescaleDB
├── shared/             # Go types shared across all services
│   └── types/          # SensorEvent, Track, Alert structs
├── design-system/      # UI design tokens and component specs
│   └── sensor-fusion-dashboard/
│       └── MASTER.md
├── design-reference/   # Stitch-generated HTML references + MVP mockup
│   ├── mvp-dashboard.html
│   ├── data-intelligence.html
│   └── merged-void-ops.html
├── docs/
│   └── superpowers/specs/
├── todo.md
├── done.md
└── CLAUDE.md
```

---

## 3. Technology Decisions

| Concern | Choice | Reason |
|---|---|---|
| Backend language | Go | Idiomatic for high-throughput systems; strong defense signal on resume |
| Event queue | Kafka | Industry standard for sensor pipelines; impressive on portfolio |
| Database | TimescaleDB | PostgreSQL extension for time-series; `time_bucket()` queries, auto-partitioning |
| Frontend framework | Next.js 16.x LTS | App Router, server components, production-grade |
| Node version | 22.22.1 | Current LTS |
| Map library | Cesium.js | Defense industry standard (real C2 systems use it); 3D globe |
| Charts | Recharts | Lightweight, React-native, good for real-time data |
| Frontend tests | Vitest + Testing Library | Fast, native ESM, co-located tests |
| E2E tests | Playwright | Cross-browser, reliable |
| Go tests | go test + testcontainers | Real Kafka/DB in integration tests |

---

## 4. Data Model

### Core Go Types (`shared/types/`)

```go
type SensorType string
const (
    GPS     SensorType = "gps"
    Radar   SensorType = "radar"
    Drone   SensorType = "drone"
    Network SensorType = "network"
    Thermal SensorType = "thermal"
)

type SensorEvent struct {
    ID         string     `json:"id"`
    Type       SensorType `json:"type"`
    Timestamp  time.Time  `json:"timestamp"`
    Lat        float64    `json:"lat"`
    Lon        float64    `json:"lon"`
    Altitude   float64    `json:"altitude,omitempty"`
    Confidence float64    `json:"confidence"`
    Payload    any        `json:"payload"`
}

type Track struct {
    ID             string    `json:"id"`
    Sources        []string  `json:"sources"`
    FusedLat       float64   `json:"fused_lat"`
    FusedLon       float64   `json:"fused_lon"`
    FusedAltitude  float64   `json:"fused_altitude"`
    Confidence     float64   `json:"confidence"`
    Heading        float64   `json:"heading"`
    Speed          float64   `json:"speed"`
    Classification string    `json:"classification"`
    LastSeen       time.Time `json:"last_seen"`
    KalmanState    []float64 `json:"kalman_state,omitempty"`
}

type Alert struct {
    ID        string    `json:"id"`
    Severity  string    `json:"severity"`
    Message   string    `json:"message"`
    TrackID   string    `json:"track_id,omitempty"`
    Timestamp time.Time `json:"timestamp"`
}
```

### TimescaleDB Schema

```sql
CREATE TABLE sensor_events (
    time        TIMESTAMPTZ      NOT NULL,
    id          TEXT,
    type        TEXT,
    lat         DOUBLE PRECISION,
    lon         DOUBLE PRECISION,
    altitude    DOUBLE PRECISION,          -- first-class; meaningful for GPS/Radar
    confidence  DOUBLE PRECISION,
    payload     JSONB                      -- sensor-specific extra fields
);
SELECT create_hypertable('sensor_events', 'time');

CREATE TABLE fused_tracks (
    time           TIMESTAMPTZ      NOT NULL,
    track_id       TEXT,
    fused_lat      DOUBLE PRECISION,
    fused_lon      DOUBLE PRECISION,
    fused_altitude DOUBLE PRECISION,
    heading        DOUBLE PRECISION,
    speed          DOUBLE PRECISION,
    confidence     DOUBLE PRECISION,
    classification TEXT,
    sources        TEXT[],
    kalman_state   JSONB                   -- serialised Kalman filter state vector
);
SELECT create_hypertable('fused_tracks', 'time');

CREATE TABLE alerts (
    time       TIMESTAMPTZ NOT NULL,
    id         TEXT,
    severity   TEXT,                       -- 'critical' | 'warning' | 'info'
    message    TEXT,
    track_id   TEXT
);
SELECT create_hypertable('alerts', 'time');
```

### REST API Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/health` | Health check |
| `GET` | `/api/tracks` | Latest position of all active tracks |
| `GET` | `/api/tracks/:id/history` | Time-series history for a single track |
| `GET` | `/api/alerts` | Recent alerts (last 100, paginated) |
| `GET` | `/api/sensors/status` | Per-sensor-type health: derived via `SELECT type, AVG(confidence), MAX(time) FROM sensor_events WHERE time > now()-'1 minute' GROUP BY type` |
| `GET` | `/api/events/timeline` | Event timeline data for the last N minutes |
| `WS` | `/ws` | WebSocket connection for real-time `Track` + `Alert` push |

### WebSocket Message Envelope

```json
{
  "type": "<discriminator>",
  "timestamp": "2026-03-25T14:23:07Z",
  "payload": {}
}
```

Valid `type` discriminator values:

| Value | Payload content |
|---|---|
| `track_update` | Full `Track` object |
| `alert` | Full `Alert` object |
| `sensor_status` | Array of `{ type, avg_confidence, last_seen }` |
| `ping` | Empty `{}` — keepalive |

---

## 5. UI Design

**Theme:** Void Ops
**Design system:** `design-system/sensor-fusion-dashboard/MASTER.md`
**MVP reference:** `design-reference/mvp-dashboard.html`

### Color Tokens
| Token | Value |
|---|---|
| Background | `#0A0A0F` |
| Surface | `#12121A` |
| Surface Elevated | `#1C1C2A` |
| Border | `#2A2A3A` |
| Primary / Active | `#00FF88` |
| Data / Info | `#00D4FF` |
| Danger | `#FF3366` |
| Warning | `#FFAA00` |
| Text | `#E0E0E0` |
| Muted | `#6B6B7A` |

**Font:** JetBrains Mono (single typeface system)
**Corners:** 2px max (sharp, military terminal)
**Glow:** `box-shadow: 0 0 8px rgba(0,255,136,0.25)` on active elements

### Layout
- **Navbar:** Brand + nav tabs (Map / Analytics / Sensors / Alerts / Reports) + search + user clearance
- **Sidebar (220px):** Sensor sources with status dots + signal %, active filters, operator card
- **Map (flex: 1):** Cesium 3D globe, track markers, telemetry overlay, map controls
- **Right panel (360px):** Bento stats (Fusion Score, Active Tracks, False Positives, Kalman Δ), confidence chart, incident log, action buttons
- **Footer:** System version, links, operational status

---

## 6. Build Order

1. `infra/` — docker-compose: Kafka + Zookeeper + TimescaleDB
2. `shared/types/` — Go structs used by all services
3. `simulator/` — sensor event generator publishing to Kafka
4. `engine/` — Kafka consumer → fusion → TimescaleDB writer
5. `api/` — REST + WebSocket server reading from DB + broadcasting
6. `dashboard/` — Next.js 16 with Cesium map consuming WebSocket

Each layer: **write tests → implement → run tests → move to done.md**

---

## 7. Testing Strategy

| Service | Type | Tool | Coverage |
|---|---|---|---|
| simulator | Unit | go test | Event generation, Kafka producer error handling |
| engine | Unit | go test | Kalman filter, confidence scoring, track merge, false positive filter |
| engine | Integration | go test + testcontainers | Kafka → fuse → TimescaleDB full pipeline |
| api | Unit | go test | Route handlers, WebSocket hub broadcast |
| api | Integration | go test + httptest | REST endpoint shapes, WS message delivery |
| dashboard | Unit | Vitest | Custom hooks: useTracks, useAlerts, useWebSocket |
| dashboard | Component | Vitest + Testing Library | Panel, Alert, Timeline render correctness |
| dashboard | E2E | Playwright | Full app load, map render, live update flow |

---

## 8. Constraints

- Always write and run tests after every implementation task
- Update `todo.md` and `done.md` after every task
- No direct DB calls from the frontend — all data through the API layer
- Processing engine stateless per event (Kalman state tracked per track ID, not globally)
- No force-push to main; no `--no-verify` on commits
- All sensor events share a common envelope schema
- WebSocket messages use JSON with a `type` discriminator field
