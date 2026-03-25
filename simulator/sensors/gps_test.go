package sensors_test

import (
	"strings"
	"testing"
	"time"

	"github.com/sensor-fusion/shared/types"
	"github.com/sensor-fusion/simulator/sensors"
)

func TestGenerateGPS(t *testing.T) {
	event := sensors.GenerateGPS()

	t.Run("type is GPS", func(t *testing.T) {
		if event.Type != types.GPS {
			t.Errorf("expected type %q, got %q", types.GPS, event.Type)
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

	t.Run("confidence in [0, 1]", func(t *testing.T) {
		if event.Confidence < 0.0 || event.Confidence > 1.0 {
			t.Errorf("confidence %f out of range [0.0, 1.0]", event.Confidence)
		}
	})

	t.Run("altitude non-negative", func(t *testing.T) {
		if event.Altitude < 0 {
			t.Errorf("altitude %f is negative", event.Altitude)
		}
	})

	t.Run("ID starts with gps-", func(t *testing.T) {
		if !strings.HasPrefix(event.ID, "gps-") {
			t.Errorf("ID %q does not start with 'gps-'", event.ID)
		}
	})

	t.Run("timestamp is recent", func(t *testing.T) {
		delta := time.Since(event.Timestamp)
		if delta < 0 || delta > time.Second {
			t.Errorf("timestamp %v not within last 1 second (delta %v)", event.Timestamp, delta)
		}
	})
}
