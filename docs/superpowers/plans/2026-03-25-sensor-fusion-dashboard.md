# Sensor Fusion Dashboard — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a full-stack real-time sensor fusion pipeline from simulator to dashboard, with Kafka, TimescaleDB, Go backend, and Next.js 16 + Cesium 3D globe frontend.

**Architecture:** Monorepo with 4 Go services (shared types, simulator, engine, API) and 1 Next.js dashboard. Kafka connects simulator→engine, engine→API. TimescaleDB stores time-series data. WebSocket pushes live updates to the dashboard.

**Tech Stack:** Go 1.22+, Kafka, TimescaleDB, Next.js 16.x LTS (Node 22.22.1), Cesium.js, Vitest, Playwright, Docker Compose

**Spec:** `docs/superpowers/specs/2026-03-25-sensor-fusion-dashboard-design.md`
**Design System:** `design-system/sensor-fusion-dashboard/MASTER.md`
**MVP Reference:** `design-reference/mvp-dashboard.html`

---

## Phase 1: Foundation (Infra + Types + Simulator)

### Task 1: Project Scaffold + Git + Docker Compose

**Files:**
- Create: `.gitignore`
- Create: `infra/docker-compose.yml`
- Create: `infra/timescaledb/init.sql`
- Create: `go.mod`
- Create: `todo.md`
- Create: `done.md`

- [ ] **Step 1: Initialize git repo**

```bash
git init
```

- [ ] **Step 2: Create .gitignore**

```gitignore
# Go
*.exe
*.test
*.out
/vendor/
bin/

# Node
node_modules/
.next/
dashboard/.next/
dashboard/node_modules/

# IDE
.idea/
.vscode/
*.swp

# Env
.env
.env.local

# OS
.DS_Store
Thumbs.db

# Docker volumes
infra/data/

# Superpowers brainstorm sessions
.superpowers/
```

- [ ] **Step 3: Create docker-compose.yml**

```yaml
# infra/docker-compose.yml
services:
  zookeeper:
    image: confluentinc/cp-zookeeper:7.7.1
    environment:
      ZOOKEEPER_CLIENT_PORT: 2181
      ZOOKEEPER_TICK_TIME: 2000
    ports:
      - "2181:2181"

  kafka:
    image: confluentinc/cp-kafka:7.7.1
    depends_on:
      - zookeeper
    ports:
      - "9092:9092"
    environment:
      KAFKA_BROKER_ID: 1
      KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
      KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://localhost:9092
      KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
      KAFKA_AUTO_CREATE_TOPICS_ENABLE: "true"

  timescaledb:
    image: timescale/timescaledb:latest-pg16
    ports:
      - "5432:5432"
    environment:
      POSTGRES_USER: sensor
      POSTGRES_PASSWORD: sensor_pass
      POSTGRES_DB: sensor_fusion
    volumes:
      - ./timescaledb/init.sql:/docker-entrypoint-initdb.d/init.sql
      - tsdb_data:/var/lib/postgresql/data

volumes:
  tsdb_data:
```

- [ ] **Step 4: Create TimescaleDB init script**

```sql
-- infra/timescaledb/init.sql
CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE sensor_events (
    time        TIMESTAMPTZ      NOT NULL,
    id          TEXT,
    type        TEXT,
    lat         DOUBLE PRECISION,
    lon         DOUBLE PRECISION,
    altitude    DOUBLE PRECISION,
    confidence  DOUBLE PRECISION,
    payload     JSONB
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
    kalman_state   JSONB
);
SELECT create_hypertable('fused_tracks', 'time');

CREATE TABLE alerts (
    time       TIMESTAMPTZ NOT NULL,
    id         TEXT,
    severity   TEXT,
    message    TEXT,
    track_id   TEXT
);
SELECT create_hypertable('alerts', 'time');

-- Useful indexes
CREATE INDEX idx_sensor_events_type ON sensor_events (type, time DESC);
CREATE INDEX idx_fused_tracks_id ON fused_tracks (track_id, time DESC);
CREATE INDEX idx_alerts_severity ON alerts (severity, time DESC);
```

- [ ] **Step 5: Initialize Go module**

```bash
go mod init github.com/sensor-fusion-dashboard
```

- [ ] **Step 6: Create todo.md and done.md**

```markdown
# todo.md
## Phase 1: Foundation
- [ ] Task 1: Project scaffold + Git + Docker Compose
- [ ] Task 2: Shared Go types
- [ ] Task 3: GPS sensor generator
- [ ] Task 4: Kafka producer client
- [ ] Task 5: Remaining sensor generators
- [ ] Task 6: Simulator main + integration

## Phase 2: Backend Pipeline
- [ ] Task 7: Kafka consumer
- [ ] Task 8: Kalman filter
- [ ] Task 9: Confidence scoring + track fusion
- [ ] Task 10: TimescaleDB store
- [ ] Task 10b: Anomaly detection + false positive filter
- [ ] Task 11: Engine main + integration
- [ ] Task 12: REST API handlers
- [ ] Task 13: WebSocket hub
- [ ] Task 14: API main + Kafka subscriber

## Phase 3: Dashboard
- [ ] Task 15: Next.js scaffold + Void Ops theme
- [ ] Task 16: WebSocket hook + data hooks
- [ ] Task 17: Cesium map component
- [ ] Task 18: Sidebar + right panel
- [ ] Task 19: Alert feed + event timeline
- [ ] Task 20: E2E tests + polish
```

- [ ] **Step 7: Start infra and verify**

```bash
cd infra && docker compose up -d
docker compose ps  # all 3 services healthy
docker compose exec timescaledb psql -U sensor -d sensor_fusion -c "\dt"  # 3 tables
```

- [ ] **Step 8: Commit**

```bash
git add .gitignore infra/ go.mod todo.md done.md CLAUDE.md TEAM.md .claude/ design-system/ design-reference/ docs/
git commit -m "chore: scaffold project with Docker Compose (Kafka, TimescaleDB)"
```

---

### Task 2: Shared Go Types

**Files:**
- Create: `shared/types/sensor.go`
- Create: `shared/types/track.go`
- Create: `shared/types/alert.go`
- Create: `shared/types/envelope.go`
- Test: `shared/types/types_test.go`

- [ ] **Step 1: Write failing test for SensorEvent JSON round-trip**

```go
// shared/types/types_test.go
package types_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/sensor-fusion-dashboard/shared/types"
)

func TestSensorEventJSONRoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	event := types.SensorEvent{
		ID:         "gps-001",
		Type:       types.GPS,
		Timestamp:  now,
		Lat:        34.0522,
		Lon:        -118.2437,
		Altitude:   150.5,
		Confidence: 0.94,
		Payload:    map[string]any{"satellites": 12},
	}

	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded types.SensorEvent
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.ID != event.ID {
		t.Errorf("ID: got %q, want %q", decoded.ID, event.ID)
	}
	if decoded.Type != types.GPS {
		t.Errorf("Type: got %q, want %q", decoded.Type, types.GPS)
	}
	if decoded.Lat != event.Lat {
		t.Errorf("Lat: got %f, want %f", decoded.Lat, event.Lat)
	}
	if decoded.Confidence != 0.94 {
		t.Errorf("Confidence: got %f, want 0.94", decoded.Confidence)
	}
}

func TestTrackJSONRoundTrip(t *testing.T) {
	track := types.Track{
		ID:             "TRK-001",
		Sources:        []string{"gps-001", "rdr-007"},
		FusedLat:       34.0530,
		FusedLon:       -118.2428,
		FusedAltitude:  155.0,
		Confidence:     0.91,
		Heading:        45.0,
		Speed:          12.5,
		Classification: "aircraft",
		LastSeen:       time.Now().UTC().Truncate(time.Millisecond),
		KalmanState:    []float64{34.053, -118.2428, 12.5, 45.0},
	}

	data, err := json.Marshal(track)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded types.Track
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.ID != track.ID {
		t.Errorf("ID: got %q, want %q", decoded.ID, track.ID)
	}
	if len(decoded.Sources) != 2 {
		t.Errorf("Sources: got %d, want 2", len(decoded.Sources))
	}
	if decoded.Classification != "aircraft" {
		t.Errorf("Classification: got %q, want %q", decoded.Classification, "aircraft")
	}
}

func TestAlertJSONRoundTrip(t *testing.T) {
	alert := types.Alert{
		ID:        "ALT-001",
		Severity:  "critical",
		Message:   "Track merge conflict",
		TrackID:   "TRK-001",
		Timestamp: time.Now().UTC().Truncate(time.Millisecond),
	}

	data, err := json.Marshal(alert)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded types.Alert
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.Severity != "critical" {
		t.Errorf("Severity: got %q, want %q", decoded.Severity, "critical")
	}
}

func TestWSEnvelopeJSON(t *testing.T) {
	env := types.WSEnvelope{
		Type:      "track_update",
		Timestamp: time.Now().UTC().Truncate(time.Millisecond),
		Payload:   json.RawMessage(`{"id":"TRK-001"}`),
	}

	data, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded types.WSEnvelope
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.Type != "track_update" {
		t.Errorf("Type: got %q, want %q", decoded.Type, "track_update")
	}
}

func TestSensorTypeConstants(t *testing.T) {
	all := types.AllSensorTypes()
	if len(all) != 5 {
		t.Fatalf("AllSensorTypes: got %d, want 5", len(all))
	}
	expected := map[types.SensorType]bool{
		types.GPS: true, types.Radar: true, types.Drone: true,
		types.Network: true, types.Thermal: true,
	}
	for _, st := range all {
		if !expected[st] {
			t.Errorf("unexpected sensor type: %q", st)
		}
	}
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
go test ./shared/types/ -v
```

Expected: FAIL — package not found.

- [ ] **Step 3: Implement shared types**

```go
// shared/types/sensor.go
package types

import "time"

type SensorType string

const (
	GPS     SensorType = "gps"
	Radar   SensorType = "radar"
	Drone   SensorType = "drone"
	Network SensorType = "network"
	Thermal SensorType = "thermal"
)

func AllSensorTypes() []SensorType {
	return []SensorType{GPS, Radar, Drone, Network, Thermal}
}

type SensorEvent struct {
	ID         string     `json:"id"`
	Type       SensorType `json:"type"`
	Timestamp  time.Time  `json:"timestamp"`
	Lat        float64    `json:"lat"`
	Lon        float64    `json:"lon"`
	Altitude   float64    `json:"altitude,omitempty"`
	Confidence float64    `json:"confidence"`
	Payload    any        `json:"payload,omitempty"`
}
```

```go
// shared/types/track.go
package types

import "time"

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
```

```go
// shared/types/alert.go
package types

import "time"

type Alert struct {
	ID        string    `json:"id"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
	TrackID   string    `json:"track_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}
```

```go
// shared/types/envelope.go
package types

import (
	"encoding/json"
	"time"
)

type WSEnvelope struct {
	Type      string          `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
}
```

- [ ] **Step 4: Run tests — verify all pass**

```bash
go test ./shared/types/ -v
```

Expected: 5 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add shared/
git commit -m "feat: add shared Go types (SensorEvent, Track, Alert, WSEnvelope)"
```

---

### Task 3: GPS Sensor Generator

**Files:**
- Create: `simulator/sensors/generator.go` (interface)
- Create: `simulator/sensors/gps.go`
- Test: `simulator/sensors/gps_test.go`

- [ ] **Step 1: Write failing test for GPS generator**

```go
// simulator/sensors/gps_test.go
package sensors_test

import (
	"testing"

	"github.com/sensor-fusion-dashboard/shared/types"
	"github.com/sensor-fusion-dashboard/simulator/sensors"
)

func TestGPSGenerator_Generate(t *testing.T) {
	gen := sensors.NewGPSGenerator("gps-test-001")

	event := gen.Generate()

	if event.Type != types.GPS {
		t.Errorf("Type: got %q, want %q", event.Type, types.GPS)
	}
	if event.ID == "" {
		t.Error("ID should not be empty")
	}
	if event.Lat < -90 || event.Lat > 90 {
		t.Errorf("Lat out of range: %f", event.Lat)
	}
	if event.Lon < -180 || event.Lon > 180 {
		t.Errorf("Lon out of range: %f", event.Lon)
	}
	if event.Confidence < 0 || event.Confidence > 1 {
		t.Errorf("Confidence out of range: %f", event.Confidence)
	}
	if event.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}
}

func TestGPSGenerator_ImplementsInterface(t *testing.T) {
	var _ sensors.Generator = sensors.NewGPSGenerator("gps-test")
}

func TestGPSGenerator_DriftsBetweenCalls(t *testing.T) {
	gen := sensors.NewGPSGenerator("gps-drift-test")
	e1 := gen.Generate()
	e2 := gen.Generate()

	// Position should drift slightly, not be identical
	if e1.Lat == e2.Lat && e1.Lon == e2.Lon {
		t.Error("GPS should drift between calls")
	}
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
go test ./simulator/sensors/ -v
```

Expected: FAIL — package not found.

- [ ] **Step 3: Implement Generator interface and GPS generator**

```go
// simulator/sensors/generator.go
package sensors

import "github.com/sensor-fusion-dashboard/shared/types"

type Generator interface {
	Generate() types.SensorEvent
	SensorID() string
	SensorType() types.SensorType
}
```

```go
// simulator/sensors/gps.go
package sensors

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/sensor-fusion-dashboard/shared/types"
)

type GPSGenerator struct {
	id        string
	lat       float64
	lon       float64
	altitude  float64
	seqNum    int
}

func NewGPSGenerator(id string) *GPSGenerator {
	return &GPSGenerator{
		id:       id,
		lat:      34.0522 + (rand.Float64()-0.5)*0.01,
		lon:      -118.2437 + (rand.Float64()-0.5)*0.01,
		altitude: 100 + rand.Float64()*500,
	}
}

func (g *GPSGenerator) Generate() types.SensorEvent {
	// Drift position slightly
	g.lat += (rand.Float64() - 0.5) * 0.001
	g.lon += (rand.Float64() - 0.5) * 0.001
	g.altitude += (rand.Float64() - 0.5) * 10
	g.seqNum++

	// Confidence varies: 0.75–0.99 (GPS is generally reliable)
	confidence := 0.75 + rand.Float64()*0.24

	return types.SensorEvent{
		ID:         fmt.Sprintf("%s-%06d", g.id, g.seqNum),
		Type:       types.GPS,
		Timestamp:  time.Now().UTC(),
		Lat:        g.lat,
		Lon:        g.lon,
		Altitude:   g.altitude,
		Confidence: confidence,
		Payload: map[string]any{
			"satellites":  8 + rand.Intn(8),
			"hdop":        0.5 + rand.Float64()*2.0,
		},
	}
}

func (g *GPSGenerator) SensorID() string          { return g.id }
func (g *GPSGenerator) SensorType() types.SensorType { return types.GPS }
```

- [ ] **Step 4: Run tests — verify all pass**

```bash
go test ./simulator/sensors/ -v
```

Expected: 3 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add simulator/sensors/
git commit -m "feat: add GPS sensor generator with drift simulation"
```

---

### Task 4: Kafka Producer Client

**Files:**
- Create: `simulator/kafka/producer.go`
- Test: `simulator/kafka/producer_test.go`

- [ ] **Step 1: Add kafka-go dependency**

```bash
go get github.com/segmentio/kafka-go
```

- [ ] **Step 2: Write failing test for Kafka producer**

```go
// simulator/kafka/producer_test.go
package kafka_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/sensor-fusion-dashboard/shared/types"
	"github.com/sensor-fusion-dashboard/simulator/kafka"
)

func TestNewProducer(t *testing.T) {
	p, err := kafka.NewProducer("localhost:9092", "sensor.raw")
	if err != nil {
		t.Skipf("Kafka not available: %v", err)
	}
	defer p.Close()
}

func TestProducer_SendEvent(t *testing.T) {
	p, err := kafka.NewProducer("localhost:9092", "sensor.raw")
	if err != nil {
		t.Skipf("Kafka not available: %v", err)
	}
	defer p.Close()

	event := types.SensorEvent{
		ID:         "test-gps-001",
		Type:       types.GPS,
		Timestamp:  time.Now().UTC(),
		Lat:        34.0522,
		Lon:        -118.2437,
		Confidence: 0.94,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = p.SendEvent(ctx, event)
	if err != nil {
		t.Fatalf("SendEvent: %v", err)
	}
}

func TestProducer_SendEventJSON(t *testing.T) {
	event := types.SensorEvent{
		ID:   "test-001",
		Type: types.GPS,
		Lat:  34.0,
		Lon:  -118.0,
	}
	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded types.SensorEvent
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.ID != "test-001" {
		t.Errorf("ID: got %q, want %q", decoded.ID, "test-001")
	}
}
```

- [ ] **Step 3: Implement Kafka producer**

```go
// simulator/kafka/producer.go
package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	kafkago "github.com/segmentio/kafka-go"
	"github.com/sensor-fusion-dashboard/shared/types"
)

type Producer struct {
	writer *kafkago.Writer
}

func NewProducer(broker, topic string) (*Producer, error) {
	w := &kafkago.Writer{
		Addr:     kafkago.TCP(broker),
		Topic:    topic,
		Balancer: &kafkago.LeastBytes{},
	}
	return &Producer{writer: w}, nil
}

func (p *Producer) SendEvent(ctx context.Context, event types.SensorEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	return p.writer.WriteMessages(ctx, kafkago.Message{
		Key:   []byte(event.ID),
		Value: data,
	})
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
```

- [ ] **Step 4: Run tests — verify pass**

```bash
go test ./simulator/kafka/ -v
```

Expected: JSON test passes; Kafka tests pass if Docker infra is up, skip otherwise.

- [ ] **Step 5: Commit**

```bash
git add simulator/kafka/ go.mod go.sum
git commit -m "feat: add Kafka producer client for sensor events"
```

---

### Task 5: Remaining Sensor Generators (Radar, Drone, Network, Thermal)

**Files:**
- Create: `simulator/sensors/radar.go`
- Create: `simulator/sensors/drone.go`
- Create: `simulator/sensors/network.go`
- Create: `simulator/sensors/thermal.go`
- Test: `simulator/sensors/all_test.go`

- [ ] **Step 1: Write failing test for all generators**

```go
// simulator/sensors/all_test.go
package sensors_test

import (
	"testing"

	"github.com/sensor-fusion-dashboard/shared/types"
	"github.com/sensor-fusion-dashboard/simulator/sensors"
)

func TestAllGenerators(t *testing.T) {
	tests := []struct {
		name     string
		gen      sensors.Generator
		wantType types.SensorType
	}{
		{"Radar", sensors.NewRadarGenerator("rdr-001"), types.Radar},
		{"Drone", sensors.NewDroneGenerator("drn-001"), types.Drone},
		{"Network", sensors.NewNetworkGenerator("net-001"), types.Network},
		{"Thermal", sensors.NewThermalGenerator("thm-001"), types.Thermal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := tt.gen.Generate()
			if event.Type != tt.wantType {
				t.Errorf("Type: got %q, want %q", event.Type, tt.wantType)
			}
			if event.ID == "" {
				t.Error("ID should not be empty")
			}
			if event.Confidence < 0 || event.Confidence > 1 {
				t.Errorf("Confidence out of range: %f", event.Confidence)
			}
			if event.Timestamp.IsZero() {
				t.Error("Timestamp should not be zero")
			}

			// Generate twice — should produce different events
			e2 := tt.gen.Generate()
			if e2.ID == event.ID {
				t.Error("IDs should be unique between calls")
			}
		})
	}
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
go test ./simulator/sensors/ -run TestAllGenerators -v
```

Expected: FAIL — functions not found.

- [ ] **Step 3: Implement all 4 generators**

Each generator follows the same pattern as GPS but with sensor-specific characteristics:

- **Radar:** lower confidence (0.60–0.95), includes bearing/range in payload, wider position drift
- **Drone:** includes heading/speed/battery in payload, altitude 50–500m, confidence 0.70–0.98
- **Network:** lat/lon are fixed (network nodes don't move), confidence varies (0.40–0.99), includes signal_strength/packet_loss in payload
- **Thermal:** lat/lon drift very slowly, includes temperature/anomaly_score in payload, confidence 0.50–0.90

Create each file: `simulator/sensors/radar.go`, `simulator/sensors/drone.go`, `simulator/sensors/network.go`, `simulator/sensors/thermal.go` following the same structure as `gps.go`.

- [ ] **Step 4: Run tests — verify all pass**

```bash
go test ./simulator/sensors/ -v
```

Expected: All 6 tests PASS (3 GPS + 1 all-generators with 4 subtests).

- [ ] **Step 5: Commit**

```bash
git add simulator/sensors/
git commit -m "feat: add Radar, Drone, Network, Thermal sensor generators"
```

---

### Task 6: Simulator Main + Integration Test

**Files:**
- Create: `simulator/cmd/main.go`
- Create: `simulator/sim.go` (Simulator orchestrator)
- Test: `simulator/sim_test.go`

- [ ] **Step 1: Write failing test for simulator orchestrator**

```go
// simulator/sim_test.go
package simulator_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/sensor-fusion-dashboard/shared/types"
	"github.com/sensor-fusion-dashboard/simulator"
)

// mockSender captures events instead of sending to Kafka
type mockSender struct {
	mu     sync.Mutex
	events []types.SensorEvent
}

func (m *mockSender) SendEvent(ctx context.Context, event types.SensorEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, event)
	return nil
}

func (m *mockSender) Close() error { return nil }

func (m *mockSender) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.events)
}

func TestSimulator_ProducesEvents(t *testing.T) {
	sender := &mockSender{}
	sim := simulator.New(sender, 50*time.Millisecond) // fast tick for test

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	sim.Run(ctx)

	count := sender.Count()
	if count == 0 {
		t.Fatal("expected events to be produced")
	}
	// 300ms / 50ms tick = ~6 ticks, 5 sensors each = ~30 events, give margin
	if count < 10 {
		t.Errorf("expected at least 10 events, got %d", count)
	}
}

func TestSimulator_AllSensorTypes(t *testing.T) {
	sender := &mockSender{}
	sim := simulator.New(sender, 50*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	sim.Run(ctx)

	typesSeen := map[types.SensorType]bool{}
	sender.mu.Lock()
	for _, e := range sender.events {
		typesSeen[e.Type] = true
	}
	sender.mu.Unlock()

	for _, st := range types.AllSensorTypes() {
		if !typesSeen[st] {
			t.Errorf("missing sensor type: %s", st)
		}
	}
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
go test ./simulator/ -v
```

- [ ] **Step 3: Implement simulator orchestrator**

```go
// simulator/sim.go
package simulator

import (
	"context"
	"log"
	"time"

	"github.com/sensor-fusion-dashboard/shared/types"
	"github.com/sensor-fusion-dashboard/simulator/sensors"
)

type EventSender interface {
	SendEvent(ctx context.Context, event types.SensorEvent) error
	Close() error
}

type Simulator struct {
	generators []sensors.Generator
	sender     EventSender
	interval   time.Duration
}

func New(sender EventSender, interval time.Duration) *Simulator {
	return &Simulator{
		generators: []sensors.Generator{
			sensors.NewGPSGenerator("GPS-01"),
			sensors.NewRadarGenerator("RDR-07"),
			sensors.NewDroneGenerator("DRN-03"),
			sensors.NewNetworkGenerator("NET-04"),
			sensors.NewThermalGenerator("THM-05"),
		},
		sender:   sender,
		interval: interval,
	}
}

func (s *Simulator) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for _, gen := range s.generators {
				event := gen.Generate()
				if err := s.sender.SendEvent(ctx, event); err != nil {
					log.Printf("send error [%s]: %v", gen.SensorID(), err)
				}
			}
		}
	}
}
```

- [ ] **Step 4: Implement main.go**

```go
// simulator/cmd/main.go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sensor-fusion-dashboard/simulator"
	"github.com/sensor-fusion-dashboard/simulator/kafka"
)

func main() {
	broker := envOr("KAFKA_BROKER", "localhost:9092")
	topic := envOr("KAFKA_TOPIC", "sensor.raw")
	intervalStr := envOr("SIM_INTERVAL", "1s")

	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		log.Fatalf("invalid SIM_INTERVAL: %v", err)
	}

	producer, err := kafka.NewProducer(broker, topic)
	if err != nil {
		log.Fatalf("kafka producer: %v", err)
	}
	defer producer.Close()

	sim := simulator.New(producer, interval)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	log.Printf("simulator starting: broker=%s topic=%s interval=%s", broker, topic, interval)
	sim.Run(ctx)
	log.Println("simulator stopped")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
```

- [ ] **Step 5: Run tests — verify all pass**

```bash
go test ./simulator/... -v
```

- [ ] **Step 6: Build and smoke test with Kafka**

```bash
go build -o bin/simulator ./simulator/cmd/
# With Docker infra running:
timeout 5 ./bin/simulator || true
# Check Kafka topic has messages:
docker compose -f infra/docker-compose.yml exec kafka kafka-console-consumer --bootstrap-server localhost:9092 --topic sensor.raw --from-beginning --max-messages 5
```

- [ ] **Step 7: Commit**

```bash
git add simulator/ bin/
git commit -m "feat: simulator orchestrator with all 5 sensor types publishing to Kafka"
```

---

## Phase 2: Backend Pipeline (Engine + API)

### Task 7: Kafka Consumer

**Files:**
- Create: `engine/consumer/consumer.go`
- Test: `engine/consumer/consumer_test.go`

- [ ] **Step 1: Write failing test for consumer**

```go
// engine/consumer/consumer_test.go
package consumer_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"github.com/sensor-fusion-dashboard/engine/consumer"
	"github.com/sensor-fusion-dashboard/shared/types"
)

func TestConsumer_DecodesEvent(t *testing.T) {
	event := types.SensorEvent{
		ID: "test-001", Type: types.GPS, Lat: 34.0, Lon: -118.0,
		Timestamp: time.Now().UTC(), Confidence: 0.9,
	}
	data, _ := json.Marshal(event)

	decoded, err := consumer.DecodeEvent(data)
	if err != nil {
		t.Fatalf("DecodeEvent: %v", err)
	}
	if decoded.ID != "test-001" {
		t.Errorf("ID: got %q, want %q", decoded.ID, "test-001")
	}
}

func TestConsumer_RejectsInvalidJSON(t *testing.T) {
	_, err := consumer.DecodeEvent([]byte("not json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
go test ./engine/consumer/ -v
```

- [ ] **Step 3: Implement consumer**

```go
// engine/consumer/consumer.go
package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	kafkago "github.com/segmentio/kafka-go"
	"github.com/sensor-fusion-dashboard/shared/types"
)

type EventHandler func(ctx context.Context, event types.SensorEvent) error

func DecodeEvent(data []byte) (types.SensorEvent, error) {
	var event types.SensorEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return event, fmt.Errorf("decode sensor event: %w", err)
	}
	return event, nil
}

type Consumer struct {
	reader  *kafkago.Reader
	handler EventHandler
}

func New(broker, topic, groupID string, handler EventHandler) *Consumer {
	r := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers: []string{broker},
		Topic:   topic,
		GroupID: groupID,
	})
	return &Consumer{reader: r, handler: handler}
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil // context cancelled
			}
			log.Printf("read error: %v", err)
			continue
		}

		event, err := DecodeEvent(msg.Value)
		if err != nil {
			log.Printf("decode error: %v", err)
			continue
		}

		if err := c.handler(ctx, event); err != nil {
			log.Printf("handler error: %v", err)
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
```

- [ ] **Step 4: Run tests — verify pass**

```bash
go test ./engine/consumer/ -v
```

- [ ] **Step 5: Commit**

```bash
git add engine/consumer/
git commit -m "feat: Kafka consumer with event decoder for engine"
```

---

### Task 8: Kalman Filter

**Files:**
- Create: `engine/fusion/kalman.go`
- Test: `engine/fusion/kalman_test.go`

- [ ] **Step 1: Write failing test for Kalman filter**

```go
// engine/fusion/kalman_test.go
package fusion_test

import (
	"math"
	"testing"

	"github.com/sensor-fusion-dashboard/engine/fusion"
)

func TestKalmanFilter_ConvergesOnMeasurement(t *testing.T) {
	kf := fusion.NewKalmanFilter(0.0, 0.0) // initial state

	// Feed 10 measurements near (34.05, -118.24)
	for i := 0; i < 10; i++ {
		kf.Update(34.05, -118.24, 0.9)
	}

	lat, lon := kf.State()
	if math.Abs(lat-34.05) > 0.01 {
		t.Errorf("lat should converge near 34.05, got %f", lat)
	}
	if math.Abs(lon-(-118.24)) > 0.01 {
		t.Errorf("lon should converge near -118.24, got %f", lon)
	}
}

func TestKalmanFilter_HighConfidenceWeighedMore(t *testing.T) {
	kf := fusion.NewKalmanFilter(0.0, 0.0)

	// Low confidence measurement far away
	kf.Update(50.0, 50.0, 0.1)
	lat1, _ := kf.State()

	kf2 := fusion.NewKalmanFilter(0.0, 0.0)
	// High confidence measurement far away
	kf2.Update(50.0, 50.0, 0.99)
	lat2, _ := kf2.State()

	// High-confidence filter should move further toward measurement
	if lat2 <= lat1 {
		t.Errorf("high confidence should pull state more: low=%f high=%f", lat1, lat2)
	}
}

func TestKalmanFilter_ExportState(t *testing.T) {
	kf := fusion.NewKalmanFilter(34.0, -118.0)
	kf.Update(34.05, -118.05, 0.9)

	state := kf.ExportState()
	if len(state) < 2 {
		t.Errorf("state should have at least 2 values, got %d", len(state))
	}
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
go test ./engine/fusion/ -v
```

- [ ] **Step 3: Implement simplified Kalman filter**

```go
// engine/fusion/kalman.go
package fusion

type KalmanFilter struct {
	lat        float64
	lon        float64
	uncertainty float64 // process uncertainty
}

func NewKalmanFilter(initLat, initLon float64) *KalmanFilter {
	return &KalmanFilter{
		lat:        initLat,
		lon:        initLon,
		uncertainty: 1.0, // initial high uncertainty
	}
}

func (kf *KalmanFilter) Update(measLat, measLon, confidence float64) {
	// Measurement noise inversely proportional to confidence
	measNoise := 1.0 - confidence + 0.01 // avoid division by zero

	// Kalman gain
	gain := kf.uncertainty / (kf.uncertainty + measNoise)

	// Update state
	kf.lat += gain * (measLat - kf.lat)
	kf.lon += gain * (measLon - kf.lon)

	// Update uncertainty
	kf.uncertainty = (1 - gain) * kf.uncertainty

	// Add process noise (things move)
	kf.uncertainty += 0.01
}

func (kf *KalmanFilter) State() (lat, lon float64) {
	return kf.lat, kf.lon
}

func (kf *KalmanFilter) Uncertainty() float64 {
	return kf.uncertainty
}

func (kf *KalmanFilter) ExportState() []float64 {
	return []float64{kf.lat, kf.lon, kf.uncertainty}
}
```

- [ ] **Step 4: Run tests — verify pass**

```bash
go test ./engine/fusion/ -v
```

- [ ] **Step 5: Commit**

```bash
git add engine/fusion/
git commit -m "feat: Kalman filter for sensor fusion with confidence weighting"
```

---

### Task 9: Confidence Scoring + Track Fusion Manager

**Files:**
- Create: `engine/fusion/tracker.go`
- Test: `engine/fusion/tracker_test.go`

- [ ] **Step 1: Write failing test for track fusion**

```go
// engine/fusion/tracker_test.go
package fusion_test

import (
	"testing"
	"time"

	"github.com/sensor-fusion-dashboard/engine/fusion"
	"github.com/sensor-fusion-dashboard/shared/types"
)

func TestTracker_NewEventCreatesTrack(t *testing.T) {
	tracker := fusion.NewTracker(0.01) // merge radius in degrees

	event := types.SensorEvent{
		ID: "gps-001", Type: types.GPS, Lat: 34.05, Lon: -118.24,
		Confidence: 0.9, Timestamp: time.Now().UTC(),
	}

	tracks := tracker.Process(event)
	if len(tracks) != 1 {
		t.Fatalf("expected 1 track, got %d", len(tracks))
	}
	if tracks[0].Confidence <= 0 {
		t.Error("track should have positive confidence")
	}
}

func TestTracker_NearbyEventsMerge(t *testing.T) {
	tracker := fusion.NewTracker(0.01)

	e1 := types.SensorEvent{
		ID: "gps-001", Type: types.GPS, Lat: 34.050, Lon: -118.240,
		Confidence: 0.9, Timestamp: time.Now().UTC(),
	}
	e2 := types.SensorEvent{
		ID: "rdr-007", Type: types.Radar, Lat: 34.051, Lon: -118.239,
		Confidence: 0.85, Timestamp: time.Now().UTC(),
	}

	tracker.Process(e1)
	tracks := tracker.Process(e2)

	// Should still be 1 track (merged), with 2 sources
	merged := false
	for _, tr := range tracks {
		if len(tr.Sources) >= 2 {
			merged = true
			break
		}
	}
	if !merged {
		t.Error("nearby events should merge into one track with multiple sources")
	}
}

func TestTracker_FarEventsStaySeparate(t *testing.T) {
	tracker := fusion.NewTracker(0.01)

	e1 := types.SensorEvent{
		ID: "gps-001", Type: types.GPS, Lat: 34.05, Lon: -118.24,
		Confidence: 0.9, Timestamp: time.Now().UTC(),
	}
	e2 := types.SensorEvent{
		ID: "rdr-007", Type: types.Radar, Lat: 40.71, Lon: -74.00,
		Confidence: 0.85, Timestamp: time.Now().UTC(),
	}

	tracker.Process(e1)
	tracks := tracker.Process(e2)

	if len(tracks) < 2 {
		t.Errorf("far events should be separate tracks, got %d", len(tracks))
	}
}

func TestTracker_ConfidenceIncreasesWithFusion(t *testing.T) {
	tracker := fusion.NewTracker(0.01)

	e1 := types.SensorEvent{
		ID: "gps-001", Type: types.GPS, Lat: 34.050, Lon: -118.240,
		Confidence: 0.7, Timestamp: time.Now().UTC(),
	}
	tracks1 := tracker.Process(e1)
	conf1 := tracks1[0].Confidence

	e2 := types.SensorEvent{
		ID: "rdr-007", Type: types.Radar, Lat: 34.051, Lon: -118.239,
		Confidence: 0.8, Timestamp: time.Now().UTC(),
	}
	tracks2 := tracker.Process(e2)

	// Find the merged track
	var conf2 float64
	for _, tr := range tracks2 {
		if len(tr.Sources) >= 2 {
			conf2 = tr.Confidence
			break
		}
	}

	if conf2 <= conf1 {
		t.Errorf("fused confidence should increase: before=%f after=%f", conf1, conf2)
	}
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
go test ./engine/fusion/ -run TestTracker -v
```

- [ ] **Step 3: Implement tracker**

```go
// engine/fusion/tracker.go
package fusion

import (
	"fmt"
	"math"
	"time"

	"github.com/sensor-fusion-dashboard/shared/types"
)

type trackedObject struct {
	track  types.Track
	kalman *KalmanFilter
}

type Tracker struct {
	objects     map[string]*trackedObject
	mergeRadius float64
	nextID      int
}

func NewTracker(mergeRadius float64) *Tracker {
	return &Tracker{
		objects:     make(map[string]*trackedObject),
		mergeRadius: mergeRadius,
	}
}

func (t *Tracker) Process(event types.SensorEvent) []types.Track {
	// Try to find a nearby existing track to merge with
	for id, obj := range t.objects {
		dist := haversineSimple(obj.track.FusedLat, obj.track.FusedLon, event.Lat, event.Lon)
		if dist < t.mergeRadius {
			// Merge into existing track
			obj.kalman.Update(event.Lat, event.Lon, event.Confidence)
			lat, lon := obj.kalman.State()
			obj.track.FusedLat = lat
			obj.track.FusedLon = lon
			obj.track.FusedAltitude = event.Altitude
			obj.track.LastSeen = event.Timestamp
			obj.track.KalmanState = obj.kalman.ExportState()

			// Add source if not already present
			if !containsSource(obj.track.Sources, event.ID) {
				obj.track.Sources = append(obj.track.Sources, event.ID)
			}

			// Confidence increases with more sources
			obj.track.Confidence = t.computeConfidence(obj)
			t.objects[id] = obj
			return t.allTracks()
		}
	}

	// No nearby track — create new one
	t.nextID++
	trackID := fmt.Sprintf("TRK-%04d", t.nextID)
	kf := NewKalmanFilter(event.Lat, event.Lon)
	kf.Update(event.Lat, event.Lon, event.Confidence)

	t.objects[trackID] = &trackedObject{
		track: types.Track{
			ID:             trackID,
			Sources:        []string{event.ID},
			FusedLat:       event.Lat,
			FusedLon:       event.Lon,
			FusedAltitude:  event.Altitude,
			Confidence:     event.Confidence,
			Classification: "unknown",
			LastSeen:       event.Timestamp,
			KalmanState:    kf.ExportState(),
		},
		kalman: kf,
	}

	return t.allTracks()
}

func (t *Tracker) computeConfidence(obj *trackedObject) float64 {
	// Base: Kalman uncertainty inverted
	base := 1.0 - obj.kalman.Uncertainty()
	if base < 0 {
		base = 0.1
	}

	// Bonus for multiple sources (multi-sensor fusion)
	sourceBonus := math.Min(float64(len(obj.track.Sources))*0.05, 0.2)

	conf := base + sourceBonus
	if conf > 1.0 {
		conf = 1.0
	}
	return conf
}

func (t *Tracker) allTracks() []types.Track {
	tracks := make([]types.Track, 0, len(t.objects))
	for _, obj := range t.objects {
		tracks = append(tracks, obj.track)
	}
	return tracks
}

func haversineSimple(lat1, lon1, lat2, lon2 float64) float64 {
	// Simplified: degree distance (good enough for merge radius comparison)
	dlat := lat2 - lat1
	dlon := lon2 - lon1
	return math.Sqrt(dlat*dlat + dlon*dlon)
}

func containsSource(sources []string, id string) bool {
	for _, s := range sources {
		if s == id {
			return true
		}
	}
	return false
}
```

- [ ] **Step 4: Run tests — verify pass**

```bash
go test ./engine/fusion/ -v
```

- [ ] **Step 5: Commit**

```bash
git add engine/fusion/
git commit -m "feat: track fusion manager with merge detection and confidence scoring"
```

---

### Task 10: TimescaleDB Store

**Files:**
- Create: `engine/store/store.go`
- Test: `engine/store/store_test.go`

- [ ] **Step 1: Add pgx dependency**

```bash
go get github.com/jackc/pgx/v5
```

- [ ] **Step 2: Write failing test**

```go
// engine/store/store_test.go
package store_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/sensor-fusion-dashboard/engine/store"
	"github.com/sensor-fusion-dashboard/shared/types"
)

func getTestDSN() string {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		dsn = "postgres://sensor:sensor_pass@localhost:5432/sensor_fusion?sslmode=disable"
	}
	return dsn
}

func TestStore_InsertSensorEvent(t *testing.T) {
	s, err := store.New(context.Background(), getTestDSN())
	if err != nil {
		t.Skipf("DB not available: %v", err)
	}
	defer s.Close()

	event := types.SensorEvent{
		ID: "test-gps-001", Type: types.GPS, Lat: 34.05, Lon: -118.24,
		Altitude: 150.0, Confidence: 0.94, Timestamp: time.Now().UTC(),
	}

	err = s.InsertSensorEvent(context.Background(), event)
	if err != nil {
		t.Fatalf("InsertSensorEvent: %v", err)
	}
}

func TestStore_InsertTrack(t *testing.T) {
	s, err := store.New(context.Background(), getTestDSN())
	if err != nil {
		t.Skipf("DB not available: %v", err)
	}
	defer s.Close()

	track := types.Track{
		ID: "TRK-0001", Sources: []string{"gps-001", "rdr-007"},
		FusedLat: 34.053, FusedLon: -118.242, Confidence: 0.91,
		Classification: "aircraft", LastSeen: time.Now().UTC(),
		KalmanState: []float64{34.053, -118.242, 0.05},
	}

	err = s.InsertTrack(context.Background(), track)
	if err != nil {
		t.Fatalf("InsertTrack: %v", err)
	}
}

func TestStore_InsertAlert(t *testing.T) {
	s, err := store.New(context.Background(), getTestDSN())
	if err != nil {
		t.Skipf("DB not available: %v", err)
	}
	defer s.Close()

	alert := types.Alert{
		ID: "ALT-001", Severity: "critical", Message: "Track merge conflict",
		TrackID: "TRK-0001", Timestamp: time.Now().UTC(),
	}

	err = s.InsertAlert(context.Background(), alert)
	if err != nil {
		t.Fatalf("InsertAlert: %v", err)
	}
}
```

- [ ] **Step 3: Implement store**

```go
// engine/store/store.go
package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sensor-fusion-dashboard/shared/types"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect to db: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) InsertSensorEvent(ctx context.Context, e types.SensorEvent) error {
	payload, _ := json.Marshal(e.Payload)
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sensor_events (time, id, type, lat, lon, altitude, confidence, payload)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		e.Timestamp, e.ID, string(e.Type), e.Lat, e.Lon, e.Altitude, e.Confidence, payload,
	)
	return err
}

func (s *Store) InsertTrack(ctx context.Context, t types.Track) error {
	kalman, _ := json.Marshal(t.KalmanState)
	_, err := s.pool.Exec(ctx,
		`INSERT INTO fused_tracks (time, track_id, fused_lat, fused_lon, fused_altitude,
		 heading, speed, confidence, classification, sources, kalman_state)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		t.LastSeen, t.ID, t.FusedLat, t.FusedLon, t.FusedAltitude,
		t.Heading, t.Speed, t.Confidence, t.Classification, t.Sources, kalman,
	)
	return err
}

func (s *Store) InsertAlert(ctx context.Context, a types.Alert) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO alerts (time, id, severity, message, track_id)
		 VALUES ($1, $2, $3, $4, $5)`,
		a.Timestamp, a.ID, a.Severity, a.Message, a.TrackID,
	)
	return err
}

func (s *Store) Close() { s.pool.Close() }
```

- [ ] **Step 4: Run tests (requires Docker infra up)**

```bash
go test ./engine/store/ -v
```

- [ ] **Step 5: Commit**

```bash
git add engine/store/ go.mod go.sum
git commit -m "feat: TimescaleDB store for sensor events, tracks, and alerts"
```

---

### Task 10b: Anomaly Detection + False Positive Filter

**Files:**
- Create: `engine/anomaly/detector.go`
- Test: `engine/anomaly/detector_test.go`

- [ ] **Step 1: Write failing test**

```go
// engine/anomaly/detector_test.go
package anomaly_test

import (
	"testing"
	"time"

	"github.com/sensor-fusion-dashboard/engine/anomaly"
	"github.com/sensor-fusion-dashboard/shared/types"
)

func TestDetector_LowConfidenceTriggersAlert(t *testing.T) {
	d := anomaly.NewDetector(0.3) // threshold

	track := types.Track{
		ID: "TRK-001", Confidence: 0.2, Sources: []string{"net-001"},
		LastSeen: time.Now().UTC(),
	}

	alerts := d.Evaluate(track)
	if len(alerts) == 0 {
		t.Error("expected alert for low-confidence track")
	}
	if alerts[0].Severity != "warning" {
		t.Errorf("severity: got %q, want warning", alerts[0].Severity)
	}
}

func TestDetector_HighConfidenceNoAlert(t *testing.T) {
	d := anomaly.NewDetector(0.3)
	track := types.Track{ID: "TRK-002", Confidence: 0.9, Sources: []string{"gps-001", "rdr-007"}}
	alerts := d.Evaluate(track)
	if len(alerts) != 0 {
		t.Errorf("expected no alerts, got %d", len(alerts))
	}
}

func TestDetector_SingleSourceFlagged(t *testing.T) {
	d := anomaly.NewDetector(0.3)
	track := types.Track{
		ID: "TRK-003", Confidence: 0.6, Sources: []string{"rdr-007"},
		LastSeen: time.Now().UTC(),
	}
	alerts := d.Evaluate(track)
	found := false
	for _, a := range alerts {
		if a.Severity == "info" {
			found = true
		}
	}
	if !found {
		t.Error("single-source track should produce info alert")
	}
}

func TestDetector_IsFalsePositive(t *testing.T) {
	d := anomaly.NewDetector(0.3)
	if d.IsFalsePositive(types.Track{Confidence: 0.05, Sources: []string{"net-001"}}) != true {
		t.Error("very low confidence single-source should be false positive")
	}
	if d.IsFalsePositive(types.Track{Confidence: 0.9, Sources: []string{"gps-001", "rdr-007"}}) != false {
		t.Error("high confidence multi-source should not be false positive")
	}
}
```

- [ ] **Step 2: Implement anomaly detector**

```go
// engine/anomaly/detector.go
package anomaly

import (
	"fmt"
	"time"

	"github.com/sensor-fusion-dashboard/shared/types"
)

type Detector struct {
	lowConfThreshold float64
}

func NewDetector(lowConfThreshold float64) *Detector {
	return &Detector{lowConfThreshold: lowConfThreshold}
}

func (d *Detector) Evaluate(track types.Track) []types.Alert {
	var alerts []types.Alert
	now := time.Now().UTC()

	if track.Confidence < d.lowConfThreshold {
		alerts = append(alerts, types.Alert{
			ID:        fmt.Sprintf("ALT-%s-%d", track.ID, now.UnixMilli()),
			Severity:  "warning",
			Message:   fmt.Sprintf("Low confidence track: %.1f%%", track.Confidence*100),
			TrackID:   track.ID,
			Timestamp: now,
		})
	}

	if len(track.Sources) == 1 {
		alerts = append(alerts, types.Alert{
			ID:        fmt.Sprintf("ALT-SS-%s-%d", track.ID, now.UnixMilli()),
			Severity:  "info",
			Message:   fmt.Sprintf("Single-source track from %s", track.Sources[0]),
			TrackID:   track.ID,
			Timestamp: now,
		})
	}

	return alerts
}

func (d *Detector) IsFalsePositive(track types.Track) bool {
	return track.Confidence < 0.1 && len(track.Sources) <= 1
}
```

- [ ] **Step 3: Run tests**

```bash
go test ./engine/anomaly/ -v
```

- [ ] **Step 4: Commit**

```bash
git add engine/anomaly/
git commit -m "feat: anomaly detection with low-confidence and single-source alerting"
```

---

### Task 11: Engine Main + Integration

**Files:**
- Create: `engine/engine.go`
- Create: `engine/cmd/main.go`
- Test: `engine/engine_test.go`

- [ ] **Step 1: Write failing test for engine processing**

```go
// engine/engine_test.go
package engine_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/sensor-fusion-dashboard/engine"
	"github.com/sensor-fusion-dashboard/shared/types"
)

type mockStore struct {
	mu     sync.Mutex
	events []types.SensorEvent
	tracks []types.Track
	alerts []types.Alert
}

func (m *mockStore) InsertSensorEvent(_ context.Context, e types.SensorEvent) error {
	m.mu.Lock(); defer m.mu.Unlock()
	m.events = append(m.events, e); return nil
}
func (m *mockStore) InsertTrack(_ context.Context, t types.Track) error {
	m.mu.Lock(); defer m.mu.Unlock()
	m.tracks = append(m.tracks, t); return nil
}
func (m *mockStore) InsertAlert(_ context.Context, a types.Alert) error {
	m.mu.Lock(); defer m.mu.Unlock()
	m.alerts = append(m.alerts, a); return nil
}
func (m *mockStore) Close() {}

type mockPublisher struct {
	mu       sync.Mutex
	messages [][]byte
}

func (m *mockPublisher) Publish(_ context.Context, data []byte) error {
	m.mu.Lock(); defer m.mu.Unlock()
	m.messages = append(m.messages, data); return nil
}
func (m *mockPublisher) Close() error { return nil }

func TestEngine_ProcessEvent(t *testing.T) {
	st := &mockStore{}
	pub := &mockPublisher{}
	eng := engine.New(st, pub, 0.01, 0.3)

	event := types.SensorEvent{
		ID: "gps-001", Type: types.GPS, Lat: 34.05, Lon: -118.24,
		Confidence: 0.9, Timestamp: time.Now().UTC(),
	}

	err := eng.ProcessEvent(context.Background(), event)
	if err != nil {
		t.Fatalf("ProcessEvent: %v", err)
	}

	st.mu.Lock()
	defer st.mu.Unlock()
	if len(st.events) != 1 {
		t.Errorf("stored events: got %d, want 1", len(st.events))
	}
	if len(st.tracks) != 1 {
		t.Errorf("stored tracks: got %d, want 1", len(st.tracks))
	}

	pub.mu.Lock()
	defer pub.mu.Unlock()
	if len(pub.messages) == 0 {
		t.Error("expected fused track to be published to Kafka")
	}
}

func TestEngine_FalsePositiveFiltered(t *testing.T) {
	st := &mockStore{}
	pub := &mockPublisher{}
	eng := engine.New(st, pub, 0.01, 0.3)

	event := types.SensorEvent{
		ID: "net-noise-001", Type: types.Network, Lat: 0.001, Lon: 0.001,
		Confidence: 0.05, Timestamp: time.Now().UTC(),
	}

	eng.ProcessEvent(context.Background(), event)

	pub.mu.Lock()
	defer pub.mu.Unlock()
	// False positives should NOT be published
	if len(pub.messages) > 0 {
		t.Error("false positive should not be published to Kafka")
	}
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
go test ./engine/ -v -run TestEngine
```

- [ ] **Step 3: Implement engine orchestrator**

```go
// engine/engine.go
package engine

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/sensor-fusion-dashboard/engine/anomaly"
	"github.com/sensor-fusion-dashboard/engine/fusion"
	"github.com/sensor-fusion-dashboard/shared/types"
)

type Store interface {
	InsertSensorEvent(ctx context.Context, e types.SensorEvent) error
	InsertTrack(ctx context.Context, t types.Track) error
	InsertAlert(ctx context.Context, a types.Alert) error
	Close()
}

type Publisher interface {
	Publish(ctx context.Context, data []byte) error
	Close() error
}

type Engine struct {
	store    Store
	pub      Publisher
	tracker  *fusion.Tracker
	detector *anomaly.Detector
}

func New(store Store, pub Publisher, mergeRadius, anomalyThreshold float64) *Engine {
	return &Engine{
		store:    store,
		pub:      pub,
		tracker:  fusion.NewTracker(mergeRadius),
		detector: anomaly.NewDetector(anomalyThreshold),
	}
}

func (e *Engine) ProcessEvent(ctx context.Context, event types.SensorEvent) error {
	// Store raw event
	if err := e.store.InsertSensorEvent(ctx, event); err != nil {
		log.Printf("store event error: %v", err)
	}

	// Run through fusion tracker
	tracks := e.tracker.Process(event)

	// For each updated track: evaluate, store, and publish
	for _, track := range tracks {
		// Filter false positives
		if e.detector.IsFalsePositive(track) {
			continue
		}

		// Store fused track
		if err := e.store.InsertTrack(ctx, track); err != nil {
			log.Printf("store track error: %v", err)
		}

		// Check for anomalies
		alerts := e.detector.Evaluate(track)
		for _, alert := range alerts {
			if err := e.store.InsertAlert(ctx, alert); err != nil {
				log.Printf("store alert error: %v", err)
			}
			// Publish alert
			e.publishEnvelope(ctx, "alert", alert)
		}

		// Publish fused track to sensor.fused
		e.publishEnvelope(ctx, "track_update", track)
	}

	return nil
}

func (e *Engine) publishEnvelope(ctx context.Context, msgType string, payload any) {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		log.Printf("marshal payload: %v", err)
		return
	}
	env := types.WSEnvelope{
		Type:      msgType,
		Timestamp: time.Now().UTC(),
		Payload:   payloadJSON,
	}
	data, err := json.Marshal(env)
	if err != nil {
		log.Printf("marshal envelope: %v", err)
		return
	}
	if err := e.pub.Publish(ctx, data); err != nil {
		log.Printf("publish: %v", err)
	}
}
```

- [ ] **Step 4: Implement engine/cmd/main.go**

```go
// engine/cmd/main.go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	kafkago "github.com/segmentio/kafka-go"
	"github.com/sensor-fusion-dashboard/engine"
	"github.com/sensor-fusion-dashboard/engine/consumer"
	"github.com/sensor-fusion-dashboard/engine/store"
)

func main() {
	broker := envOr("KAFKA_BROKER", "localhost:9092")
	dbDSN := envOr("DB_DSN", "postgres://sensor:sensor_pass@localhost:5432/sensor_fusion?sslmode=disable")

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	db, err := store.New(ctx, dbDSN)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer db.Close()

	fusedWriter := &kafkago.Writer{
		Addr:     kafkago.TCP(broker),
		Topic:    "sensor.fused",
		Balancer: &kafkago.LeastBytes{},
	}
	pub := &kafkaPublisher{writer: fusedWriter}
	defer pub.Close()

	eng := engine.New(db, pub, 0.01, 0.3)

	cons := consumer.New(broker, "sensor.raw", "engine-group",
		func(ctx context.Context, event types.SensorEvent) error {
			return eng.ProcessEvent(ctx, event)
		},
	)
	defer cons.Close()

	log.Printf("engine starting: broker=%s", broker)
	if err := cons.Run(ctx); err != nil {
		log.Fatalf("consumer: %v", err)
	}
}

type kafkaPublisher struct{ writer *kafkago.Writer }

func (p *kafkaPublisher) Publish(ctx context.Context, data []byte) error {
	return p.writer.WriteMessages(ctx, kafkago.Message{Value: data})
}
func (p *kafkaPublisher) Close() error { return p.writer.Close() }

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" { return v }
	return fallback
}
```

Note: add `import "github.com/sensor-fusion-dashboard/shared/types"` to the imports in main.go.

- [ ] **Step 5: Run all engine tests**

```bash
go test ./engine/... -v
```

- [ ] **Step 6: Commit**

```bash
git add engine/
git commit -m "feat: engine orchestrator with fusion, anomaly detection, dual-write to DB + Kafka"
```

---

### Task 12: REST API Handlers

**Files:**
- Create: `api/db/queries.go`
- Create: `api/handlers/router.go`
- Create: `api/handlers/health.go`
- Create: `api/handlers/tracks.go`
- Create: `api/handlers/alerts.go`
- Create: `api/handlers/sensors.go`
- Create: `api/handlers/timeline.go`
- Test: `api/handlers/handlers_test.go`

- [ ] **Step 1: Write failing tests**

```go
// api/handlers/handlers_test.go
package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sensor-fusion-dashboard/api/db"
	"github.com/sensor-fusion-dashboard/api/handlers"
	"github.com/sensor-fusion-dashboard/shared/types"
)

type mockQueries struct{}

func (m *mockQueries) GetActiveTracks(_ context.Context) ([]types.Track, error) {
	return []types.Track{{ID: "TRK-001", FusedLat: 34.05, FusedLon: -118.24, Confidence: 0.91}}, nil
}
func (m *mockQueries) GetTrackHistory(_ context.Context, id string) ([]types.Track, error) {
	return []types.Track{{ID: id, FusedLat: 34.05, FusedLon: -118.24}}, nil
}
func (m *mockQueries) GetRecentAlerts(_ context.Context, limit int) ([]types.Alert, error) {
	return []types.Alert{{ID: "ALT-001", Severity: "critical", Message: "test"}}, nil
}
func (m *mockQueries) GetSensorStatus(_ context.Context) ([]db.SensorStatusRow, error) {
	return []db.SensorStatusRow{{Type: "gps", AvgConfidence: 0.94, LastSeen: time.Now().UTC()}}, nil
}
func (m *mockQueries) GetTimeline(_ context.Context, minutes int) ([]types.Alert, error) {
	return []types.Alert{}, nil
}

func TestHealthHandler(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/health", nil)
	w := httptest.NewRecorder()
	handlers.NewRouter(&mockQueries{}, nil).ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", w.Code)
	}
}

func TestTracksHandler(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/tracks", nil)
	w := httptest.NewRecorder()
	handlers.NewRouter(&mockQueries{}, nil).ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", w.Code)
	}
	var tracks []types.Track
	json.NewDecoder(w.Body).Decode(&tracks)
	if len(tracks) != 1 {
		t.Errorf("tracks: got %d, want 1", len(tracks))
	}
}

func TestAlertsHandler(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/alerts", nil)
	w := httptest.NewRecorder()
	handlers.NewRouter(&mockQueries{}, nil).ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", w.Code)
	}
}

func TestSensorsHandler(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/sensors/status", nil)
	w := httptest.NewRecorder()
	handlers.NewRouter(&mockQueries{}, nil).ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", w.Code)
	}
}
```

- [ ] **Step 2: Implement DB query interface + types**

```go
// api/db/queries.go
package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sensor-fusion-dashboard/shared/types"
)

type SensorStatusRow struct {
	Type          string    `json:"type"`
	AvgConfidence float64   `json:"avg_confidence"`
	LastSeen      time.Time `json:"last_seen"`
}

type Querier interface {
	GetActiveTracks(ctx context.Context) ([]types.Track, error)
	GetTrackHistory(ctx context.Context, id string) ([]types.Track, error)
	GetRecentAlerts(ctx context.Context, limit int) ([]types.Alert, error)
	GetSensorStatus(ctx context.Context) ([]SensorStatusRow, error)
	GetTimeline(ctx context.Context, minutes int) ([]types.Alert, error)
}

type Queries struct{ pool *pgxpool.Pool }

func NewQueries(pool *pgxpool.Pool) *Queries { return &Queries{pool: pool} }

func (q *Queries) GetActiveTracks(ctx context.Context) ([]types.Track, error) {
	rows, err := q.pool.Query(ctx,
		`SELECT DISTINCT ON (track_id) track_id, fused_lat, fused_lon, fused_altitude,
		 heading, speed, confidence, classification, sources, time
		 FROM fused_tracks ORDER BY track_id, time DESC`)
	if err != nil { return nil, err }
	defer rows.Close()

	var tracks []types.Track
	for rows.Next() {
		var t types.Track
		if err := rows.Scan(&t.ID, &t.FusedLat, &t.FusedLon, &t.FusedAltitude,
			&t.Heading, &t.Speed, &t.Confidence, &t.Classification, &t.Sources, &t.LastSeen,
		); err != nil { return nil, err }
		tracks = append(tracks, t)
	}
	return tracks, nil
}

func (q *Queries) GetTrackHistory(ctx context.Context, id string) ([]types.Track, error) {
	rows, err := q.pool.Query(ctx,
		`SELECT track_id, fused_lat, fused_lon, confidence, time
		 FROM fused_tracks WHERE track_id = $1 ORDER BY time DESC LIMIT 100`, id)
	if err != nil { return nil, err }
	defer rows.Close()

	var tracks []types.Track
	for rows.Next() {
		var t types.Track
		rows.Scan(&t.ID, &t.FusedLat, &t.FusedLon, &t.Confidence, &t.LastSeen)
		tracks = append(tracks, t)
	}
	return tracks, nil
}

func (q *Queries) GetRecentAlerts(ctx context.Context, limit int) ([]types.Alert, error) {
	rows, err := q.pool.Query(ctx,
		`SELECT id, severity, message, track_id, time FROM alerts ORDER BY time DESC LIMIT $1`, limit)
	if err != nil { return nil, err }
	defer rows.Close()

	var alerts []types.Alert
	for rows.Next() {
		var a types.Alert
		rows.Scan(&a.ID, &a.Severity, &a.Message, &a.TrackID, &a.Timestamp)
		alerts = append(alerts, a)
	}
	return alerts, nil
}

func (q *Queries) GetSensorStatus(ctx context.Context) ([]SensorStatusRow, error) {
	rows, err := q.pool.Query(ctx,
		`SELECT type, AVG(confidence), MAX(time)
		 FROM sensor_events WHERE time > now() - interval '1 minute' GROUP BY type`)
	if err != nil { return nil, err }
	defer rows.Close()

	var result []SensorStatusRow
	for rows.Next() {
		var r SensorStatusRow
		rows.Scan(&r.Type, &r.AvgConfidence, &r.LastSeen)
		result = append(result, r)
	}
	return result, nil
}

func (q *Queries) GetTimeline(ctx context.Context, minutes int) ([]types.Alert, error) {
	return q.GetRecentAlerts(ctx, 50) // reuse alerts query for timeline
}
```

- [ ] **Step 3: Implement router + handlers**

```go
// api/handlers/router.go
package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/sensor-fusion-dashboard/api/db"
	"github.com/sensor-fusion-dashboard/api/ws"
)

func NewRouter(q db.Querier, hub *ws.Hub) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /api/tracks", func(w http.ResponseWriter, r *http.Request) {
		tracks, err := q.GetActiveTracks(r.Context())
		if err != nil { http.Error(w, err.Error(), 500); return }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tracks)
	})

	mux.HandleFunc("GET /api/tracks/{id}/history", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		tracks, err := q.GetTrackHistory(r.Context(), id)
		if err != nil { http.Error(w, err.Error(), 500); return }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tracks)
	})

	mux.HandleFunc("GET /api/alerts", func(w http.ResponseWriter, r *http.Request) {
		limitStr := r.URL.Query().Get("limit")
		limit := 100
		if limitStr != "" { limit, _ = strconv.Atoi(limitStr) }
		alerts, err := q.GetRecentAlerts(r.Context(), limit)
		if err != nil { http.Error(w, err.Error(), 500); return }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(alerts)
	})

	mux.HandleFunc("GET /api/sensors/status", func(w http.ResponseWriter, r *http.Request) {
		status, err := q.GetSensorStatus(r.Context())
		if err != nil { http.Error(w, err.Error(), 500); return }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(status)
	})

	mux.HandleFunc("GET /api/events/timeline", func(w http.ResponseWriter, r *http.Request) {
		minsStr := r.URL.Query().Get("minutes")
		mins := 10
		if minsStr != "" { mins, _ = strconv.Atoi(minsStr) }
		events, err := q.GetTimeline(r.Context(), mins)
		if err != nil { http.Error(w, err.Error(), 500); return }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(events)
	})

	if hub != nil {
		mux.HandleFunc("/ws", hub.HandleWebSocket)
	}

	// CORS middleware for dashboard
	return corsMiddleware(mux)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" { w.WriteHeader(204); return }
		next.ServeHTTP(w, r)
	})
}

// strings import used for potential future path matching
var _ = strings.TrimSpace
```

- [ ] **Step 4: Run tests**

```bash
go test ./api/handlers/ -v
```

- [ ] **Step 5: Commit**

```bash
git add api/db/ api/handlers/
git commit -m "feat: REST API handlers with router, CORS, and DB query layer"
```

---

### Task 13: WebSocket Hub

**Files:**
- Create: `api/ws/hub.go`
- Create: `api/ws/client.go`
- Test: `api/ws/hub_test.go`

- [ ] **Step 1: Add gorilla/websocket + write failing test**

```bash
go get github.com/gorilla/websocket
```

```go
// api/ws/hub_test.go
package ws_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	apiws "github.com/sensor-fusion-dashboard/api/ws"
	"github.com/sensor-fusion-dashboard/shared/types"
)

func TestHub_BroadcastReachesClient(t *testing.T) {
	hub := apiws.NewHub()
	go hub.Run()

	server := httptest.NewServer(http.HandlerFunc(hub.HandleWebSocket))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	// Give client time to register
	time.Sleep(50 * time.Millisecond)

	// Broadcast a message
	env := types.WSEnvelope{
		Type:      "track_update",
		Timestamp: time.Now().UTC(),
		Payload:   json.RawMessage(`{"id":"TRK-001"}`),
	}
	data, _ := json.Marshal(env)
	hub.Broadcast(data)

	// Read from client
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, msg, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	var received types.WSEnvelope
	json.Unmarshal(msg, &received)
	if received.Type != "track_update" {
		t.Errorf("type: got %q, want track_update", received.Type)
	}
}

func TestHub_PingKeepAlive(t *testing.T) {
	hub := apiws.NewHub()
	go hub.Run()

	// Hub should support Broadcast with ping type
	env := types.WSEnvelope{Type: "ping", Timestamp: time.Now().UTC(), Payload: json.RawMessage(`{}`)}
	data, _ := json.Marshal(env)
	// Should not panic
	hub.Broadcast(data)
}
```

- [ ] **Step 2: Implement hub + client**

```go
// api/ws/hub.go
package ws

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) Broadcast(msg []byte) {
	h.broadcast <- msg
}

func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade: %v", err)
		return
	}
	client := &Client{hub: h, conn: conn, send: make(chan []byte, 256)}
	h.register <- client
	go client.writePump()
	go client.readPump()
}
```

```go
// api/ws/client.go
package ws

import (
	"log"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadLimit(512)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("ws write: %v", err)
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
```

- [ ] **Step 3: Run tests**

```bash
go test ./api/ws/ -v
```

- [ ] **Step 4: Commit**

```bash
git add api/ws/ go.mod go.sum
git commit -m "feat: WebSocket hub with client management and broadcast"
```

---

### Task 14: API Main + Kafka Subscriber

**Files:**
- Create: `api/cmd/main.go`
- Test: integration smoke test (manual)

- [ ] **Step 1: Implement main.go**

```go
// api/cmd/main.go
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"github.com/jackc/pgx/v5/pgxpool"
	apidb "github.com/sensor-fusion-dashboard/api/db"
	"github.com/sensor-fusion-dashboard/api/handlers"
	"github.com/sensor-fusion-dashboard/api/ws"
	"github.com/sensor-fusion-dashboard/shared/types"
)

func main() {
	broker := envOr("KAFKA_BROKER", "localhost:9092")
	dbDSN := envOr("DB_DSN", "postgres://sensor:sensor_pass@localhost:5432/sensor_fusion?sslmode=disable")
	addr := envOr("API_ADDR", ":8080")

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbDSN)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	queries := apidb.NewQueries(pool)
	hub := ws.NewHub()
	go hub.Run()

	// Kafka consumer for sensor.fused → WebSocket broadcast
	go func() {
		reader := kafkago.NewReader(kafkago.ReaderConfig{
			Brokers: []string{broker},
			Topic:   "sensor.fused",
			GroupID: "api-ws-group",
		})
		defer reader.Close()

		for {
			msg, err := reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil { return }
				log.Printf("kafka read: %v", err)
				continue
			}
			hub.Broadcast(msg.Value)
		}
	}()

	// Periodic sensor_status broadcast
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done(): return
			case <-ticker.C:
				status, err := queries.GetSensorStatus(ctx)
				if err != nil { continue }
				payload, _ := json.Marshal(status)
				env := types.WSEnvelope{
					Type:      "sensor_status",
					Timestamp: time.Now().UTC(),
					Payload:   payload,
				}
				data, _ := json.Marshal(env)
				hub.Broadcast(data)
			}
		}
	}()

	router := handlers.NewRouter(queries, hub)
	server := &http.Server{Addr: addr, Handler: router}

	go func() {
		log.Printf("API server starting on %s", addr)
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	server.Shutdown(shutdownCtx)
	log.Println("API server stopped")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" { return v }
	return fallback
}
```

- [ ] **Step 2: Run full pipeline smoke test**

```bash
# Terminal 1: cd infra && docker compose up -d
# Terminal 2: go run ./simulator/cmd/
# Terminal 3: go run ./engine/cmd/
# Terminal 4: go run ./api/cmd/
# Terminal 5:
curl localhost:8080/api/health          # {"status":"ok"}
curl localhost:8080/api/tracks          # [...tracks...]
curl localhost:8080/api/alerts          # [...alerts...]
curl localhost:8080/api/sensors/status  # [...status...]
```

- [ ] **Step 3: Commit**

```bash
git add api/
git commit -m "feat: API server with REST, WebSocket, Kafka subscriber, sensor_status broadcast"
```

---

## Phase 3: Dashboard

### Task 15: Next.js Scaffold + Void Ops Theme

**Files:**
- Create: `dashboard/` (via create-next-app)
- Create: `dashboard/app/globals.css` (Void Ops tokens)
- Create: `dashboard/tailwind.config.ts` (Void Ops theme)
- Create: `dashboard/app/layout.tsx`
- Create: `dashboard/components/layout/Navbar.tsx`
- Create: `dashboard/components/layout/Footer.tsx`

- [ ] **Step 1: Scaffold Next.js project**

```bash
npx create-next-app@latest dashboard --typescript --tailwind --app --src-dir=false --import-alias="@/*" --use-npm
```

- [ ] **Step 2: Configure Void Ops theme in Tailwind**

Extend `tailwind.config.ts` with all Void Ops color tokens from MASTER.md. Set JetBrains Mono as the default font.

- [ ] **Step 3: Set up globals.css**

Import JetBrains Mono from Google Fonts. Set CSS custom properties for all Void Ops tokens. Apply dark background.

- [ ] **Step 4: Create Navbar.tsx and Footer.tsx**

**Navbar:** Brand diamond + "SENSOR FUSION" title in `#00FF88`, nav tabs (Map/Analytics/Sensors/Alerts/Reports) with active tab border-bottom, search input, bell + settings SVG icons, `OP-7 // L4` clearance badge. All JetBrains Mono. Height: 48px.

**Footer:** "© SENSOR FUSION SYS v2.4.1" left, links center (System Status, API Docs, Security), "● ALL SYSTEMS OPERATIONAL" in `#00FF88` right. Height: 32px.

Reference: `design-reference/mvp-dashboard.html` and `design-system/sensor-fusion-dashboard/MASTER.md`

- [ ] **Step 5: Create app shell layout.tsx**

Full-height flex layout: `<Navbar />` + main (sidebar + center + right panel) + `<Footer />`. All using Void Ops colors.

- [ ] **Step 6: Verify it runs**

```bash
cd dashboard && npm run dev
# Open http://localhost:3000 — should show Void Ops dark shell with navbar + footer
```

- [ ] **Step 7: Commit**

```bash
git add dashboard/
git commit -m "feat: Next.js 16 scaffold with Void Ops theme and app shell layout"
```

---

### Task 16: WebSocket Hook + Data Hooks

**Files:**
- Create: `dashboard/hooks/useWebSocket.ts`
- Create: `dashboard/hooks/useTracks.ts`
- Create: `dashboard/hooks/useAlerts.ts`
- Test: `dashboard/hooks/__tests__/useTracks.test.ts`

- [ ] **Step 1: Install Vitest + Testing Library**

```bash
cd dashboard && npm install -D vitest @testing-library/react @testing-library/jest-dom jsdom
```

- [ ] **Step 2: Write failing tests for useTracks hook**

- [ ] **Step 3: Implement hooks**

`useWebSocket` connects to `ws://localhost:8080/ws`, parses `WSEnvelope`, dispatches to `useTracks` and `useAlerts` state.

- [ ] **Step 4: Run tests**

```bash
cd dashboard && npx vitest run
```

- [ ] **Step 5: Commit**

```bash
git add dashboard/hooks/ dashboard/vitest.config.ts
git commit -m "feat: WebSocket + data hooks for real-time track/alert state"
```

---

### Task 17: Cesium Map Component

**Files:**
- Create: `dashboard/components/map/CesiumMap.tsx`
- Create: `dashboard/components/map/TrackMarker.tsx`
- Create: `dashboard/components/map/TelemetryOverlay.tsx`

- [ ] **Step 1: Install Cesium**

```bash
cd dashboard && npm install cesium resium
```

- [ ] **Step 2: Configure Cesium with Next.js**

Set up CesiumWidget with dark globe style. Configure webpack for Cesium assets.

- [ ] **Step 3: Implement CesiumMap**

Full-width/height Viewer with dark basemap, 3D globe. Subscribe to useTracks for marker positions.

- [ ] **Step 4: Implement TrackMarker**

Diamond entity per track. Color by type (GPS=green, Radar=cyan, Drone=amber). Pulsing billboard.

- [ ] **Step 5: Implement TelemetryOverlay**

Floating panel over map showing selected track's coordinates, velocity, fusion confidence.

- [ ] **Step 6: Verify in browser**

```bash
cd dashboard && npm run dev
```

- [ ] **Step 7: Commit**

```bash
git add dashboard/components/map/
git commit -m "feat: Cesium 3D globe with track markers and telemetry overlay"
```

---

### Task 18: Sidebar + Right Panel

**Files:**
- Create: `dashboard/components/panels/Sidebar.tsx`
- Create: `dashboard/components/panels/SensorStatus.tsx`
- Create: `dashboard/components/panels/RightPanel.tsx`
- Create: `dashboard/components/panels/BentoStats.tsx`
- Create: `dashboard/components/panels/ConfidenceChart.tsx`
- Create: `dashboard/components/panels/IncidentLog.tsx`
- Test: `dashboard/components/panels/__tests__/BentoStats.test.tsx`

- [ ] **Step 0: Install Recharts**

```bash
cd dashboard && npm install recharts
```

- [ ] **Step 1: Write failing component test for BentoStats**

```tsx
// dashboard/components/panels/__tests__/BentoStats.test.tsx
import { render, screen } from '@testing-library/react';
import { BentoStats } from '../BentoStats';

describe('BentoStats', () => {
  it('renders fusion score', () => {
    render(<BentoStats fusionScore={91.4} trackCount={7} falsePositives={0.02} kalmanDelta={14} />);
    expect(screen.getByText('91.4%')).toBeInTheDocument();
  });

  it('renders all stat cards', () => {
    render(<BentoStats fusionScore={91.4} trackCount={7} falsePositives={0.02} kalmanDelta={14} />);
    expect(screen.getByText('FUSION SCORE')).toBeInTheDocument();
    expect(screen.getByText('ACTIVE TRACKS')).toBeInTheDocument();
    expect(screen.getByText('FALSE POS.')).toBeInTheDocument();
  });
});
```

- [ ] **Step 2: Implement all panel components (including ConfidenceChart with Recharts)**

Follow MVP reference HTML (`design-reference/mvp-dashboard.html`) for exact layout. Use Void Ops tokens.

- [ ] **Step 3: Run tests**

- [ ] **Step 4: Commit**

```bash
git add dashboard/components/panels/
git commit -m "feat: sidebar sensor status + right panel with bento stats and incident log"
```

---

### Task 19: Alert Feed + Event Timeline

**Files:**
- Create: `dashboard/components/panels/AlertFeed.tsx`
- Create: `dashboard/components/timeline/EventTimeline.tsx`
- Test: `dashboard/components/timeline/__tests__/EventTimeline.test.tsx`

- [ ] **Step 1: Write failing test for EventTimeline**

- [ ] **Step 2: Implement AlertFeed**

Severity-colored left border, JetBrains Mono text, auto-scroll.

- [ ] **Step 3: Implement EventTimeline**

Horizontal scrollable bar with color-coded ticks. Subscribe to useAlerts for real-time updates.

- [ ] **Step 4: Run tests**

- [ ] **Step 5: Commit**

```bash
git add dashboard/components/panels/AlertFeed.tsx dashboard/components/timeline/
git commit -m "feat: alert feed with severity colors + horizontal event timeline"
```

---

### Task 20: E2E Tests + Final Polish

**Files:**
- Create: `dashboard/e2e/dashboard.spec.ts`

- [ ] **Step 1: Install Playwright**

```bash
cd dashboard && npm install -D @playwright/test && npx playwright install
```

- [ ] **Step 2: Write E2E tests**

```typescript
// dashboard/e2e/dashboard.spec.ts
import { test, expect } from '@playwright/test';

test('dashboard loads with Void Ops theme', async ({ page }) => {
  await page.goto('http://localhost:3000');
  // Check background color
  const bg = await page.evaluate(() => getComputedStyle(document.body).backgroundColor);
  expect(bg).toContain('10, 10, 15'); // #0A0A0F
});

test('navbar shows SENSOR FUSION title', async ({ page }) => {
  await page.goto('http://localhost:3000');
  await expect(page.getByText('SENSOR FUSION')).toBeVisible();
});

test('sidebar shows sensor sources', async ({ page }) => {
  await page.goto('http://localhost:3000');
  await expect(page.getByText('GPS')).toBeVisible();
  await expect(page.getByText('Radar')).toBeVisible();
});

test('map container renders', async ({ page }) => {
  await page.goto('http://localhost:3000');
  // Cesium container should exist
  const cesium = page.locator('[class*="cesium"]');
  await expect(cesium.first()).toBeVisible({ timeout: 10000 });
});
```

- [ ] **Step 3: Run E2E tests**

```bash
cd dashboard && npx playwright test
```

- [ ] **Step 4: Update todo.md → done.md**

Move all completed tasks from `todo.md` to `done.md` with completion date.

- [ ] **Step 5: Final commit**

```bash
git add .
git commit -m "feat: E2E tests + final polish — MVP complete"
```

---

## Verification Checklist

Before declaring MVP complete:

- [ ] `docker compose up -d` starts Kafka + TimescaleDB
- [ ] `go run ./simulator/cmd/` produces events to Kafka
- [ ] `go run ./engine/cmd/` consumes, fuses, writes to DB
- [ ] `go run ./api/cmd/` serves REST + WebSocket
- [ ] `curl localhost:8080/api/tracks` returns fused tracks
- [ ] `cd dashboard && npm run dev` shows Void Ops dashboard
- [ ] Cesium globe renders with live track markers
- [ ] WebSocket delivers real-time updates
- [ ] All Go tests pass: `go test ./... -v`
- [ ] All frontend tests pass: `cd dashboard && npx vitest run`
- [ ] E2E tests pass: `cd dashboard && npx playwright test`
- [ ] `todo.md` is empty, `done.md` has all tasks with dates
