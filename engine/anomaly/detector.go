package anomaly

import (
	"fmt"
	"sync"
	"time"

	"github.com/sensor-fusion/shared/types"
)

const (
	defaultMinConfidence = 0.3
	defaultMaxSpeed      = 1000.0 // m/s — above this is physically implausible
	defaultDedupWindow   = time.Second
)

// Detector checks SensorEvents and Tracks for anomalies and duplicate events.
// It is safe for concurrent use.
type Detector struct {
	mu            sync.Mutex
	minConfidence float64
	maxSpeed      float64
	dedupWindow   time.Duration
	dedup         map[string]time.Time // eventID → last seen timestamp
}

// NewDetector returns a Detector with default thresholds.
func NewDetector() *Detector {
	return &Detector{
		minConfidence: defaultMinConfidence,
		maxSpeed:      defaultMaxSpeed,
		dedupWindow:   defaultDedupWindow,
		dedup:         make(map[string]time.Time),
	}
}

// Check inspects a SensorEvent for anomalies. It returns a non-nil Alert if
// the event is suspicious (low confidence or duplicate within the dedup window),
// or nil if the event is clean.
func (d *Detector) Check(event types.SensorEvent) *types.Alert {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Prune stale dedup entries to prevent unbounded memory growth.
	if len(d.dedup) > 1000 {
		cutoff := event.Timestamp.Add(-10 * d.dedupWindow)
		for id, ts := range d.dedup {
			if ts.Before(cutoff) {
				delete(d.dedup, id)
			}
		}
	}

	// Duplicate detection — same event ID seen within the dedup window.
	if last, ok := d.dedup[event.ID]; ok {
		if event.Timestamp.Sub(last) <= d.dedupWindow {
			return &types.Alert{
				ID:        fmt.Sprintf("alert-dup-%s", event.ID),
				Severity:  "warning",
				Message:   "duplicate_event",
				TrackID:   "",
				Timestamp: event.Timestamp,
			}
		}
	}
	d.dedup[event.ID] = event.Timestamp

	// Low confidence check.
	if event.Confidence < d.minConfidence {
		return &types.Alert{
			ID:        fmt.Sprintf("alert-lowconf-%s", event.ID),
			Severity:  "warning",
			Message:   fmt.Sprintf("low_confidence: %.2f", event.Confidence),
			TrackID:   "",
			Timestamp: event.Timestamp,
		}
	}

	return nil
}

// CheckTrack inspects a fused Track for anomalies such as physically impossible
// speed values. It returns nil if the track is clean.
func (d *Detector) CheckTrack(track types.Track) *types.Alert {
	if track.Speed > d.maxSpeed {
		return &types.Alert{
			ID:        fmt.Sprintf("alert-speed-%s", track.ID),
			Severity:  "critical",
			Message:   fmt.Sprintf("impossible_speed: %.1f m/s", track.Speed),
			TrackID:   track.ID,
			Timestamp: track.LastSeen,
		}
	}
	if track.Speed > 300 && track.Speed <= d.maxSpeed {
		return &types.Alert{
			ID:        fmt.Sprintf("speed-warn-%s-%d", track.ID, time.Now().UnixMilli()),
			Severity:  "warning",
			Message:   fmt.Sprintf("HIGH SPEED OBJECT: %.0f m/s", track.Speed),
			TrackID:   track.ID,
			Timestamp: time.Now(),
		}
	}
	return nil
}
