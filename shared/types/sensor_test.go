package types

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSensorEventJSON(t *testing.T) {
	event := SensorEvent{
		ID:         "gps-001",
		Type:       GPS,
		Timestamp:  time.Date(2026, 3, 25, 14, 0, 0, 0, time.UTC),
		Lat:        34.0522,
		Lon:        -118.2437,
		Altitude:   100.0,
		Confidence: 0.94,
	}
	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded SensorEvent
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Type != GPS {
		t.Errorf("got type %q, want %q", decoded.Type, GPS)
	}
	if decoded.Confidence != 0.94 {
		t.Errorf("got confidence %f, want 0.94", decoded.Confidence)
	}
}

func TestTrackJSON(t *testing.T) {
	track := Track{
		ID:             "trk-001",
		Sources:        []string{"gps-001", "rdr-007"},
		FusedLat:       34.0530,
		FusedLon:       -118.2428,
		Confidence:     0.91,
		Classification: "aircraft",
		LastSeen:       time.Now(),
	}
	data, err := json.Marshal(track)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded Track
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(decoded.Sources) != 2 {
		t.Errorf("got %d sources, want 2", len(decoded.Sources))
	}
}

func TestAlertJSON(t *testing.T) {
	alert := Alert{
		ID:        "alert-001",
		Severity:  "critical",
		Message:   "Track merge conflict",
		TrackID:   "trk-001",
		Timestamp: time.Now(),
	}
	data, err := json.Marshal(alert)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded Alert
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Severity != "critical" {
		t.Errorf("got severity %q, want critical", decoded.Severity)
	}
}

func TestObjectIDAndLabelJSON(t *testing.T) {
	t.Run("SensorEvent ObjectID round-trips", func(t *testing.T) {
		event := SensorEvent{
			ID:         "gps-001",
			ObjectID:   "alpha-1",
			Type:       GPS,
			Timestamp:  time.Date(2026, 3, 25, 14, 0, 0, 0, time.UTC),
			Lat:        34.0522,
			Lon:        -118.2437,
			Confidence: 0.9,
		}
		data, err := json.Marshal(event)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var decoded SensorEvent
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if decoded.ObjectID != "alpha-1" {
			t.Errorf("got ObjectID %q, want %q", decoded.ObjectID, "alpha-1")
		}
	})
	t.Run("SensorEvent omits object_id when empty", func(t *testing.T) {
		event := SensorEvent{ID: "gps-001", Type: GPS, Confidence: 0.9}
		data, err := json.Marshal(event)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var m map[string]interface{}
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if _, ok := m["object_id"]; ok {
			t.Error("object_id should be omitted when empty")
		}
	})
	t.Run("Track Label round-trips", func(t *testing.T) {
		track := Track{
			ID:    "track-alpha-1",
			Label: "alpha-1",
		}
		data, err := json.Marshal(track)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var decoded Track
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if decoded.Label != "alpha-1" {
			t.Errorf("got Label %q, want %q", decoded.Label, "alpha-1")
		}
	})
	t.Run("Track omits label when empty", func(t *testing.T) {
		track := Track{ID: "track-001"}
		data, err := json.Marshal(track)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var m map[string]interface{}
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if _, ok := m["label"]; ok {
			t.Error("label should be omitted when empty")
		}
	})
}

func TestWSEnvelopeJSON(t *testing.T) {
	env := WSEnvelope{
		Type:      "track_update",
		Timestamp: time.Now(),
		Payload:   json.RawMessage(`{"id":"trk-001"}`),
	}
	data, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded WSEnvelope
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Type != "track_update" {
		t.Errorf("got type %q, want track_update", decoded.Type)
	}
}
