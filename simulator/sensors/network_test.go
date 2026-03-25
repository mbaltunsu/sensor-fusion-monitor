package sensors_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/sensor-fusion/shared/types"
	"github.com/sensor-fusion/simulator/sensors"
)

func TestGenerateNetwork(t *testing.T) {
	event := sensors.GenerateNetwork()

	t.Run("type is Network", func(t *testing.T) {
		if event.Type != types.Network {
			t.Errorf("expected type %q, got %q", types.Network, event.Type)
		}
	})

	t.Run("ID starts with net-", func(t *testing.T) {
		if !strings.HasPrefix(event.ID, "net-") {
			t.Errorf("ID %q does not start with 'net-'", event.ID)
		}
	})

	t.Run("lat in LA range", func(t *testing.T) {
		if event.Lat < 33.9 || event.Lat > 34.2 {
			t.Errorf("lat %f out of range [33.9, 34.2]", event.Lat)
		}
	})

	t.Run("lon in LA range", func(t *testing.T) {
		if event.Lon < -118.5 || event.Lon > -118.0 {
			t.Errorf("lon %f out of range [-118.5, -118.0]", event.Lon)
		}
	})

	t.Run("altitude is zero", func(t *testing.T) {
		if event.Altitude != 0 {
			t.Errorf("expected altitude 0, got %f", event.Altitude)
		}
	})

	t.Run("confidence in [0.60, 0.95]", func(t *testing.T) {
		if event.Confidence < 0.60 || event.Confidence > 0.95 {
			t.Errorf("confidence %f out of range [0.60, 0.95]", event.Confidence)
		}
	})

	t.Run("payload has required fields", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		for _, field := range []string{"packet_loss_pct", "latency_ms", "signal_dbm"} {
			if _, ok := p[field]; !ok {
				t.Errorf("payload missing field %q", field)
			}
		}
	})

	t.Run("payload packet_loss_pct in [0, 5]", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		if p["packet_loss_pct"] < 0 || p["packet_loss_pct"] > 5 {
			t.Errorf("packet_loss_pct %f out of range [0, 5]", p["packet_loss_pct"])
		}
	})

	t.Run("payload latency_ms in [1, 200]", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		if p["latency_ms"] < 1 || p["latency_ms"] > 200 {
			t.Errorf("latency_ms %f out of range [1, 200]", p["latency_ms"])
		}
	})

	t.Run("payload signal_dbm in [-90, -30]", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		if p["signal_dbm"] < -90 || p["signal_dbm"] > -30 {
			t.Errorf("signal_dbm %f out of range [-90, -30]", p["signal_dbm"])
		}
	})

	t.Run("timestamp is recent", func(t *testing.T) {
		delta := time.Since(event.Timestamp)
		if delta < 0 || delta > time.Second {
			t.Errorf("timestamp %v not within last 1 second (delta %v)", event.Timestamp, delta)
		}
	})
}
