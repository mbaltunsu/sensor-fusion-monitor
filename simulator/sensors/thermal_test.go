package sensors_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/sensor-fusion/shared/types"
	"github.com/sensor-fusion/simulator/sensors"
)

func TestGenerateThermal(t *testing.T) {
	event := sensors.GenerateThermal()

	t.Run("type is Thermal", func(t *testing.T) {
		if event.Type != types.Thermal {
			t.Errorf("expected type %q, got %q", types.Thermal, event.Type)
		}
	})

	t.Run("ID starts with thm-", func(t *testing.T) {
		if !strings.HasPrefix(event.ID, "thm-") {
			t.Errorf("ID %q does not start with 'thm-'", event.ID)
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

	t.Run("altitude is zero", func(t *testing.T) {
		if event.Altitude != 0 {
			t.Errorf("expected altitude 0, got %f", event.Altitude)
		}
	})

	t.Run("confidence in [0.75, 0.95]", func(t *testing.T) {
		if event.Confidence < 0.75 || event.Confidence > 0.95 {
			t.Errorf("confidence %f out of range [0.75, 0.95]", event.Confidence)
		}
	})

	t.Run("payload has required fields", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		for _, field := range []string{"temperature_c", "heat_signature_m2"} {
			if _, ok := p[field]; !ok {
				t.Errorf("payload missing field %q", field)
			}
		}
	})

	t.Run("payload temperature_c in [15, 45]", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		if p["temperature_c"] < 15 || p["temperature_c"] > 45 {
			t.Errorf("temperature_c %f out of range [15, 45]", p["temperature_c"])
		}
	})

	t.Run("payload heat_signature_m2 in [0.5, 50]", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		if p["heat_signature_m2"] < 0.5 || p["heat_signature_m2"] > 50 {
			t.Errorf("heat_signature_m2 %f out of range [0.5, 50]", p["heat_signature_m2"])
		}
	})

	t.Run("timestamp is recent", func(t *testing.T) {
		delta := time.Since(event.Timestamp)
		if delta < 0 || delta > time.Second {
			t.Errorf("timestamp %v not within last 1 second (delta %v)", event.Timestamp, delta)
		}
	})
}
