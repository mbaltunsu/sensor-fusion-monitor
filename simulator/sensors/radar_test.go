package sensors_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/sensor-fusion/shared/types"
	"github.com/sensor-fusion/simulator/sensors"
)

func TestGenerateRadar(t *testing.T) {
	event := sensors.GenerateRadar()

	t.Run("type is Radar", func(t *testing.T) {
		if event.Type != types.Radar {
			t.Errorf("expected type %q, got %q", types.Radar, event.Type)
		}
	})

	t.Run("ID starts with rdr-", func(t *testing.T) {
		if !strings.HasPrefix(event.ID, "rdr-") {
			t.Errorf("ID %q does not start with 'rdr-'", event.ID)
		}
	})

	t.Run("lat in LA range", func(t *testing.T) {
		if event.Lat < 33.9 || event.Lat > 34.2 {
			t.Errorf("lat %f out of range [33.9, 34.2]", event.Lat)
		}
	})

	t.Run("lon in LA range", func(t *testing.T) {
		if event.Lon < -118.5 || event.Lon > -117.9 {
			t.Errorf("lon %f out of range [-118.5, -117.9]", event.Lon)
		}
	})

	t.Run("altitude in [500, 15000]", func(t *testing.T) {
		if event.Altitude < 500 || event.Altitude > 15000 {
			t.Errorf("altitude %f out of range [500, 15000]", event.Altitude)
		}
	})

	t.Run("confidence in [0.70, 0.95]", func(t *testing.T) {
		if event.Confidence < 0.70 || event.Confidence > 0.95 {
			t.Errorf("confidence %f out of range [0.70, 0.95]", event.Confidence)
		}
	})

	t.Run("payload has required fields", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		for _, field := range []string{"range_km", "bearing_deg", "rcs"} {
			if _, ok := p[field]; !ok {
				t.Errorf("payload missing field %q", field)
			}
		}
	})

	t.Run("payload range_km in [5, 200]", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		if p["range_km"] < 5 || p["range_km"] > 200 {
			t.Errorf("range_km %f out of range [5, 200]", p["range_km"])
		}
	})

	t.Run("payload bearing_deg in [0, 360]", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		if p["bearing_deg"] < 0 || p["bearing_deg"] > 360 {
			t.Errorf("bearing_deg %f out of range [0, 360]", p["bearing_deg"])
		}
	})

	t.Run("payload rcs in [0.1, 100]", func(t *testing.T) {
		var p map[string]float64
		if err := json.Unmarshal(event.Payload, &p); err != nil {
			t.Fatalf("payload unmarshal error: %v", err)
		}
		if p["rcs"] < 0.1 || p["rcs"] > 100 {
			t.Errorf("rcs %f out of range [0.1, 100]", p["rcs"])
		}
	})

	t.Run("timestamp is recent", func(t *testing.T) {
		delta := time.Since(event.Timestamp)
		if delta < 0 || delta > time.Second {
			t.Errorf("timestamp %v not within last 1 second (delta %v)", event.Timestamp, delta)
		}
	})
}
