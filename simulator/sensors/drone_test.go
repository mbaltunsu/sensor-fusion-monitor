package sensors_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/sensor-fusion/shared/types"
	"github.com/sensor-fusion/simulator/sensors"
)

func TestGenerateDrone(t *testing.T) {
	event := sensors.GenerateDrone()

	t.Run("type is Drone", func(t *testing.T) {
		if event.Type != types.Drone {
			t.Errorf("expected type %q, got %q", types.Drone, event.Type)
		}
	})

	t.Run("ID starts with drn-", func(t *testing.T) {
		if !strings.HasPrefix(event.ID, "drn-") {
			t.Errorf("ID %q does not start with 'drn-'", event.ID)
		}
	})

	t.Run("lat in LA range", func(t *testing.T) {
		if event.Lat < 33.9 || event.Lat > 34.2 {
			t.Errorf("lat %f out of range [33.9, 34.2]", event.Lat)
		}
	})

	t.Run("lon in LA range", func(t *testing.T) {
		if event.Lon < -118.4 || event.Lon > -118.0 {
			t.Errorf("lon %f out of range [-118.4, -118.0]", event.Lon)
		}
	})

	t.Run("altitude in [50, 500]", func(t *testing.T) {
		if event.Altitude < 50 || event.Altitude > 500 {
			t.Errorf("altitude %f out of range [50, 500]", event.Altitude)
		}
	})

	t.Run("confidence in [0.80, 0.98]", func(t *testing.T) {
		if event.Confidence < 0.80 || event.Confidence > 0.98 {
			t.Errorf("confidence %f out of range [0.80, 0.98]", event.Confidence)
		}
	})

	t.Run("payload has required fields", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		for _, field := range []string{"heading_deg", "speed_mps", "battery_pct"} {
			if _, ok := p[field]; !ok {
				t.Errorf("payload missing field %q", field)
			}
		}
	})

	t.Run("payload heading_deg in [0, 360]", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		if p["heading_deg"] < 0 || p["heading_deg"] > 360 {
			t.Errorf("heading_deg %f out of range [0, 360]", p["heading_deg"])
		}
	})

	t.Run("payload speed_mps in [0, 30]", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		if p["speed_mps"] < 0 || p["speed_mps"] > 30 {
			t.Errorf("speed_mps %f out of range [0, 30]", p["speed_mps"])
		}
	})

	t.Run("payload battery_pct in [10, 100]", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		if p["battery_pct"] < 10 || p["battery_pct"] > 100 {
			t.Errorf("battery_pct %f out of range [10, 100]", p["battery_pct"])
		}
	})

	t.Run("timestamp is recent", func(t *testing.T) {
		delta := time.Since(event.Timestamp)
		if delta < 0 || delta > time.Second {
			t.Errorf("timestamp %v not within last 1 second (delta %v)", event.Timestamp, delta)
		}
	})
}
