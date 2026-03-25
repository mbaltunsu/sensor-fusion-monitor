package fusion_test

import (
	"math"
	"testing"
	"time"

	"github.com/sensor-fusion/engine/fusion"
	"github.com/sensor-fusion/shared/types"
)

func gpsEvent(id string, lat, lon, confidence float64) types.SensorEvent {
	return types.SensorEvent{
		ID:         id,
		Type:       types.GPS,
		Timestamp:  time.Now(),
		Lat:        lat,
		Lon:        lon,
		Confidence: confidence,
	}
}

func TestTrackerNewEvent(t *testing.T) {
	tr := fusion.NewTracker()
	event := gpsEvent("gps-001", 34.0522, -118.2437, 0.9)

	track, alerts := tr.ProcessEvent(event)

	if track == nil {
		t.Fatal("expected a track to be returned, got nil")
	}
	t.Run("track has a non-empty ID", func(t *testing.T) {
		if track.ID == "" {
			t.Error("track ID should not be empty")
		}
	})
	t.Run("track position near event", func(t *testing.T) {
		if math.Abs(track.FusedLat-event.Lat) > 0.001 {
			t.Errorf("FusedLat %f too far from event lat %f", track.FusedLat, event.Lat)
		}
		if math.Abs(track.FusedLon-event.Lon) > 0.001 {
			t.Errorf("FusedLon %f too far from event lon %f", track.FusedLon, event.Lon)
		}
	})
	t.Run("new track alert emitted", func(t *testing.T) {
		if len(alerts) == 0 {
			t.Error("expected a new_track alert")
		}
		found := false
		for _, a := range alerts {
			if a.Message == "new_track" {
				found = true
			}
		}
		if !found {
			t.Errorf("no alert with message=new_track in %+v", alerts)
		}
	})
	t.Run("active tracks count is 1", func(t *testing.T) {
		active := tr.GetActiveTracks()
		if len(active) != 1 {
			t.Errorf("expected 1 active track, got %d", len(active))
		}
	})
}

func TestTrackerFuseNearby(t *testing.T) {
	tr := fusion.NewTracker()

	// First event creates the track.
	ev1 := gpsEvent("gps-001", 34.0522, -118.2437, 0.9)
	track1, _ := tr.ProcessEvent(ev1)

	// Second event within 100m (~0.0009 degrees) should fuse into same track.
	ev2 := types.SensorEvent{
		ID:         "radar-001",
		Type:       types.Radar,
		Timestamp:  time.Now().Add(time.Second),
		Lat:        34.0525, // ~33m north
		Lon:        -118.2437,
		Confidence: 0.85,
	}
	track2, alerts := tr.ProcessEvent(ev2)

	t.Run("fused into same track", func(t *testing.T) {
		if track2 == nil {
			t.Fatal("expected a track")
		}
		if track1.ID != track2.ID {
			t.Errorf("expected same track ID, got %s and %s", track1.ID, track2.ID)
		}
	})
	t.Run("no new_track alert on fusion", func(t *testing.T) {
		for _, a := range alerts {
			if a.Message == "new_track" {
				t.Errorf("unexpected new_track alert on fusion: %+v", a)
			}
		}
	})
	t.Run("confidence increases after fusion", func(t *testing.T) {
		if track2.Confidence <= track1.Confidence {
			t.Errorf("confidence should increase after fusion: before=%f after=%f",
				track1.Confidence, track2.Confidence)
		}
	})
	t.Run("still one active track", func(t *testing.T) {
		active := tr.GetActiveTracks()
		if len(active) != 1 {
			t.Errorf("expected 1 active track, got %d", len(active))
		}
	})
}

func TestTrackerConfidenceFormula(t *testing.T) {
	// fused = 1 - (1-0.9)*(1-0.85) = 1 - 0.015 = 0.985
	tr := fusion.NewTracker()

	ev1 := gpsEvent("gps-001", 34.0522, -118.2437, 0.9)
	tr.ProcessEvent(ev1)

	ev2 := types.SensorEvent{
		ID:         "radar-001",
		Type:       types.Radar,
		Timestamp:  time.Now().Add(time.Second),
		Lat:        34.0523,
		Lon:        -118.2438,
		Confidence: 0.85,
	}
	track, _ := tr.ProcessEvent(ev2)

	expected := 1 - (1-0.9)*(1-0.85) // 0.985
	if math.Abs(track.Confidence-expected) > 0.001 {
		t.Errorf("confidence: got %f, want %f (tolerance 0.001)", track.Confidence, expected)
	}
}

func TestTrackerExpiry(t *testing.T) {
	tr := fusion.NewTrackerWithOptions(100, 100*time.Millisecond)

	ev := gpsEvent("gps-001", 34.0522, -118.2437, 0.9)
	tr.ProcessEvent(ev)

	// Wait longer than expiry.
	time.Sleep(150 * time.Millisecond)

	// A new event far away triggers expiry check.
	ev2 := gpsEvent("gps-002", 0.0, 0.0, 0.9)
	_, alerts := tr.ProcessEvent(ev2)

	t.Run("expired track removed", func(t *testing.T) {
		// Active tracks should contain only the new one.
		active := tr.GetActiveTracks()
		for _, tk := range active {
			if tk.ID == ev.ID {
				t.Error("expired track should have been removed")
			}
		}
	})
	t.Run("track_expired alert emitted", func(t *testing.T) {
		found := false
		for _, a := range alerts {
			if a.Message == "track_expired" {
				found = true
			}
		}
		if !found {
			t.Errorf("expected track_expired alert, got %+v", alerts)
		}
	})
}

func TestTrackerClassificationDrone(t *testing.T) {
	tr := fusion.NewTracker()
	ev := types.SensorEvent{
		ID:         "drone-001",
		Type:       types.Drone,
		Timestamp:  time.Now(),
		Lat:        34.0522,
		Lon:        -118.2437,
		Altitude:   200,
		Confidence: 0.9,
	}
	track, _ := tr.ProcessEvent(ev)
	if track.Classification != "drone" {
		t.Errorf("expected classification=drone, got %q", track.Classification)
	}
}

func TestTrackerClassificationAircraft(t *testing.T) {
	tr := fusion.NewTracker()
	ev := types.SensorEvent{
		ID:         "radar-001",
		Type:       types.Radar,
		Timestamp:  time.Now(),
		Lat:        34.0522,
		Lon:        -118.2437,
		Altitude:   5000,
		Confidence: 0.9,
	}
	track, _ := tr.ProcessEvent(ev)
	if track.Classification != "aircraft" {
		t.Errorf("expected classification=aircraft, got %q", track.Classification)
	}
}

func TestTrackerFarApartCreatesNewTrack(t *testing.T) {
	tr := fusion.NewTracker()

	ev1 := gpsEvent("gps-001", 34.0522, -118.2437, 0.9)
	tr.ProcessEvent(ev1)

	// Far away: ~111 km per degree — this is 10 degrees away.
	ev2 := gpsEvent("gps-002", 44.0522, -118.2437, 0.9)
	_, alerts := tr.ProcessEvent(ev2)

	t.Run("second track created", func(t *testing.T) {
		active := tr.GetActiveTracks()
		if len(active) != 2 {
			t.Errorf("expected 2 active tracks, got %d", len(active))
		}
	})
	t.Run("new_track alert for second event", func(t *testing.T) {
		found := false
		for _, a := range alerts {
			if a.Message == "new_track" {
				found = true
			}
		}
		if !found {
			t.Errorf("expected new_track alert for distant event, got %+v", alerts)
		}
	})
}
