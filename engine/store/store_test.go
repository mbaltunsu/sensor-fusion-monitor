//go:build integration

package store_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/sensor-fusion/engine/store"
	"github.com/sensor-fusion/shared/types"
)

const testDSN = "postgres://sensor:sensor_pass@localhost:5432/sensor_fusion?sslmode=disable"

func newStore(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.New(testDSN)
	if err != nil {
		t.Skipf("store integration: DB not available: %v", err)
	}
	t.Cleanup(s.Close)
	return s
}

func TestInsertSensorEvent(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()

	payload, _ := json.Marshal(map[string]string{"mode": "3D"})
	event := types.SensorEvent{
		ID:         "test-event-001",
		Type:       types.GPS,
		Timestamp:  time.Now().UTC(),
		Lat:        38.8977,
		Lon:        -77.0365,
		Altitude:   50.0,
		Confidence: 0.92,
		Payload:    json.RawMessage(payload),
	}

	if err := s.InsertSensorEvent(ctx, event); err != nil {
		t.Fatalf("InsertSensorEvent: %v", err)
	}

	pool := s.Pool()
	var count int
	err := pool.QueryRow(ctx,
		"SELECT count(*) FROM sensor_events WHERE id = $1", event.ID).Scan(&count)
	if err != nil {
		t.Fatalf("query back: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 row, got %d", count)
	}
}

func TestInsertTrack(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()

	track := types.Track{
		ID:             "test-track-001",
		Sources:        []string{"gps", "radar"},
		FusedLat:       38.8977,
		FusedLon:       -77.0365,
		FusedAltitude:  200.0,
		Heading:        45.0,
		Speed:          120.0,
		Confidence:     0.88,
		Classification: "aircraft",
		LastSeen:       time.Now().UTC(),
		KalmanState:    []float64{38.8977, -77.0365, 0.001, -0.001},
	}

	if err := s.InsertTrack(ctx, track); err != nil {
		t.Fatalf("InsertTrack: %v", err)
	}

	pool := s.Pool()
	var count int
	err := pool.QueryRow(ctx,
		"SELECT count(*) FROM fused_tracks WHERE track_id = $1", track.ID).Scan(&count)
	if err != nil {
		t.Fatalf("query back: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 row, got %d", count)
	}
}

func TestInsertAlert(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()

	alert := types.Alert{
		ID:        "test-alert-001",
		Severity:  "warning",
		Message:   "low_confidence",
		TrackID:   "test-track-001",
		Timestamp: time.Now().UTC(),
	}

	if err := s.InsertAlert(ctx, alert); err != nil {
		t.Fatalf("InsertAlert: %v", err)
	}

	pool := s.Pool()
	var count int
	err := pool.QueryRow(ctx,
		"SELECT count(*) FROM alerts WHERE id = $1", alert.ID).Scan(&count)
	if err != nil {
		t.Fatalf("query back: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 row, got %d", count)
	}
}
