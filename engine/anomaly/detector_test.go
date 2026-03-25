package anomaly_test

import (
	"testing"
	"time"

	"github.com/sensor-fusion/engine/anomaly"
	"github.com/sensor-fusion/shared/types"
)

func baseEvent(id string, confidence float64) types.SensorEvent {
	return types.SensorEvent{
		ID:         id,
		Type:       types.GPS,
		Timestamp:  time.Now().UTC(),
		Lat:        38.8977,
		Lon:        -77.0365,
		Confidence: confidence,
	}
}

func baseTrack(id string, speed float64) types.Track {
	return types.Track{
		ID:       id,
		Speed:    speed,
		LastSeen: time.Now().UTC(),
	}
}

func TestLowConfidenceFlagged(t *testing.T) {
	d := anomaly.NewDetector()
	event := baseEvent("ev-low-conf", 0.2)

	alert := d.Check(event)
	if alert == nil {
		t.Fatal("expected alert for low-confidence event, got nil")
	}
	if alert.Severity != "warning" {
		t.Errorf("expected severity 'warning', got %q", alert.Severity)
	}
}

func TestImpossibleSpeed(t *testing.T) {
	d := anomaly.NewDetector()
	track := baseTrack("track-fast", 1500.0)

	alert := d.CheckTrack(track)
	if alert == nil {
		t.Fatal("expected alert for impossible speed, got nil")
	}
	if alert.Severity != "critical" {
		t.Errorf("expected severity 'critical', got %q", alert.Severity)
	}
}

func TestNormalEventPasses(t *testing.T) {
	d := anomaly.NewDetector()
	event := baseEvent("ev-normal", 0.85)

	alert := d.Check(event)
	if alert != nil {
		t.Errorf("expected no alert for normal event, got %+v", alert)
	}
}

func TestDuplicateDetection(t *testing.T) {
	d := anomaly.NewDetector()
	now := time.Now().UTC()

	first := types.SensorEvent{
		ID:         "ev-dup",
		Type:       types.GPS,
		Timestamp:  now,
		Lat:        38.8977,
		Lon:        -77.0365,
		Confidence: 0.9,
	}
	second := types.SensorEvent{
		ID:         "ev-dup",
		Type:       types.GPS,
		Timestamp:  now.Add(500 * time.Millisecond), // within 1s window
		Lat:        38.8977,
		Lon:        -77.0365,
		Confidence: 0.9,
	}

	if alert := d.Check(first); alert != nil {
		t.Errorf("first event should not be flagged, got %+v", alert)
	}
	alert := d.Check(second)
	if alert == nil {
		t.Fatal("expected alert for duplicate event, got nil")
	}
	if alert.Severity != "warning" {
		t.Errorf("expected severity 'warning', got %q", alert.Severity)
	}
}

func TestDuplicateOutsideWindowPasses(t *testing.T) {
	d := anomaly.NewDetector()
	now := time.Now().UTC()

	first := types.SensorEvent{
		ID:         "ev-dup-old",
		Type:       types.GPS,
		Timestamp:  now.Add(-2 * time.Second), // 2s ago — outside 1s dedup window
		Lat:        38.8977,
		Lon:        -77.0365,
		Confidence: 0.9,
	}
	second := types.SensorEvent{
		ID:         "ev-dup-old",
		Type:       types.GPS,
		Timestamp:  now,
		Lat:        38.8977,
		Lon:        -77.0365,
		Confidence: 0.9,
	}

	d.Check(first)
	alert := d.Check(second)
	if alert != nil {
		t.Errorf("event outside dedup window should not be flagged, got %+v", alert)
	}
}

func TestNormalSpeedPasses(t *testing.T) {
	d := anomaly.NewDetector()
	track := baseTrack("track-normal", 250.0)

	alert := d.CheckTrack(track)
	if alert != nil {
		t.Errorf("expected no alert for normal speed track, got %+v", alert)
	}
}
