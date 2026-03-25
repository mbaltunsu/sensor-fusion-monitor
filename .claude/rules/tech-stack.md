# Tech Stack

## Runtime / Language
- **Backend:** Go (preferred for defense industry signal)
- **Frontend:** TypeScript / Node.js

## Frameworks
- **Frontend:** Next.js (or React), WebSocket client
- **Backend:** Go standard library + net/http or Fiber/Echo for HTTP/WebSocket

## Key Dependencies
- **Mapping:** Mapbox GL JS / Cesium / Leaflet (TBD)
- **Charts:** Recharts or D3.js
- **Message Queue:** Kafka or Redis Streams (TBD)
- **Database:** TimescaleDB or PostgreSQL
- **Real-time:** WebSocket (native browser + Go server)

## Dev Tools
- Go test (backend unit/integration tests)
- Jest / Vitest (frontend tests)
- Docker + docker-compose (local infra: DB, Kafka/Redis)
- TODO: fill in linter/formatter choices

## Conventions
- All sensor events share a common envelope schema (type, timestamp, source, payload)
- Backend uses idiomatic Go: explicit error handling, no panics in handlers
- Frontend state managed close to components; avoid global state sprawl
- WebSocket messages use JSON with a `type` discriminator field
