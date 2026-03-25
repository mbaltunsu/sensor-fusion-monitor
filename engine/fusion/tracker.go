package fusion

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/sensor-fusion/shared/types"
)

const (
	defaultThresholdMeters = 100.0
	defaultExpiry          = 120 * time.Second

	// Altitude thresholds for classification.
	altitudeDroneMax    = 1000.0 // metres — below this may be a drone
	altitudeAircraftMin = 1000.0 // metres — above this is aircraft
)

// ActiveTrack holds a fused Track together with its Kalman state.
type ActiveTrack struct {
	Track  types.Track
	Kalman *KalmanFilter
}

// Tracker fuses incoming SensorEvents into Tracks using ObjectID-based
// association with nearest-neighbour spatial fallback and Bayesian confidence fusion.
type Tracker struct {
	mu          sync.RWMutex
	tracks      map[string]*ActiveTrack
	objectIndex map[string]string // objectID → trackID
	threshold   float64           // merge radius in metres
	expiry      time.Duration     // how long without an update before a track expires
}

// NewTracker creates a Tracker with default threshold (100 m) and expiry (120 s).
func NewTracker() *Tracker {
	return NewTrackerWithOptions(defaultThresholdMeters, defaultExpiry)
}

// NewTrackerWithOptions creates a Tracker with custom threshold and expiry.
func NewTrackerWithOptions(thresholdMeters float64, expiry time.Duration) *Tracker {
	return &Tracker{
		tracks:      make(map[string]*ActiveTrack),
		objectIndex: make(map[string]string),
		threshold:   thresholdMeters,
		expiry:      expiry,
	}
}

// ProcessEvent associates the event with an existing track or creates a new one.
// It returns the updated/created Track and any Alerts generated.
func (t *Tracker) ProcessEvent(event types.SensorEvent) (*types.Track, []*types.Alert) {
	t.mu.Lock()
	defer t.mu.Unlock()

	alerts := t.expireStale(event.Timestamp)

	var at *ActiveTrack

	// 1. ObjectID-based lookup (primary).
	if event.ObjectID != "" {
		if trackID, ok := t.objectIndex[event.ObjectID]; ok {
			at = t.tracks[trackID]
		}
	}

	// 2. Spatial proximity fallback — only for anonymous events (no ObjectID).
	// If an ObjectID is present and not found in the index, it's a new object.
	if at == nil && event.ObjectID == "" {
		nearest, dist := t.findNearest(event.Lat, event.Lon)
		if nearest != nil && dist <= t.threshold {
			at = nearest
		}
	}

	if at != nil {
		// Fuse into existing track.
		at.Kalman.Update(event.Lat, event.Lon, event.Timestamp)

		predLat, predLon := at.Kalman.Predict(event.Timestamp)
		at.Track.FusedLat = predLat
		at.Track.FusedLon = predLon
		if event.Altitude > 0 {
			at.Track.FusedAltitude = event.Altitude
		}
		at.Track.Confidence = 1 - (1-at.Track.Confidence)*(1-event.Confidence)
		at.Track.LastSeen = event.Timestamp
		at.Track.KalmanState = at.Kalman.GetState()

		if !containsSource(at.Track.Sources, string(event.Type)) {
			at.Track.Sources = append(at.Track.Sources, string(event.Type))
		}

		at.Track.Classification = t.classifyTrack(at.Track, event)

		// Compute speed and heading from Kalman velocity state.
		state := at.Kalman.GetState()
		if len(state) >= 4 {
			vlat := state[2]
			vlon := state[3]
			speedLat := vlat * 111320
			speedLon := vlon * 111320 * math.Cos(state[0]*math.Pi/180)
			at.Track.Speed = math.Sqrt(speedLat*speedLat + speedLon*speedLon)
			at.Track.Heading = math.Atan2(speedLon, speedLat) * 180 / math.Pi
			if at.Track.Heading < 0 {
				at.Track.Heading += 360
			}
		}

		// Alert: multi-sensor confirmation.
		if len(at.Track.Sources) >= 3 {
			alerts = append(alerts, &types.Alert{
				ID:        fmt.Sprintf("multi-%s-%d", at.Track.ID, event.Timestamp.UnixMilli()),
				Severity:  "info",
				Message:   "MULTI-SENSOR CONFIRMATION",
				TrackID:   at.Track.ID,
				Timestamp: event.Timestamp,
			})
		}
		// Alert: high confidence lock.
		if at.Track.Confidence > 0.95 {
			alerts = append(alerts, &types.Alert{
				ID:        fmt.Sprintf("lock-%s-%d", at.Track.ID, event.Timestamp.UnixMilli()),
				Severity:  "info",
				Message:   "HIGH CONFIDENCE LOCK",
				TrackID:   at.Track.ID,
				Timestamp: event.Timestamp,
			})
		}

		result := at.Track
		return &result, alerts
	}

	// Create new track.
	var id string
	if event.ObjectID != "" {
		id = "track-" + event.ObjectID
	} else {
		id = fmt.Sprintf("track-%s", event.ID)
	}

	kf := NewKalmanFilter(event.Lat, event.Lon, event.Timestamp)
	newTrack := types.Track{
		ID:             id,
		Label:          event.ObjectID,
		Sources:        []string{string(event.Type)},
		FusedLat:       event.Lat,
		FusedLon:       event.Lon,
		FusedAltitude:  event.Altitude,
		Confidence:     event.Confidence,
		Classification: t.classify(event),
		LastSeen:       event.Timestamp,
		KalmanState:    kf.GetState(),
	}

	t.tracks[id] = &ActiveTrack{Track: newTrack, Kalman: kf}
	if event.ObjectID != "" {
		t.objectIndex[event.ObjectID] = id
	}

	severity := "info"
	message := "new_track"
	if newTrack.Classification == "drone" {
		severity = "warning"
		message = "UNIDENTIFIED DRONE DETECTED"
	}
	alerts = append(alerts, &types.Alert{
		ID:        fmt.Sprintf("alert-new-%s", id),
		Severity:  severity,
		Message:   message,
		TrackID:   id,
		Timestamp: event.Timestamp,
	})

	return &newTrack, alerts
}

// GetActiveTracks returns a snapshot of all currently active tracks.
func (t *Tracker) GetActiveTracks() []types.Track {
	t.mu.RLock()
	defer t.mu.RUnlock()

	out := make([]types.Track, 0, len(t.tracks))
	for _, at := range t.tracks {
		out = append(out, at.Track)
	}
	return out
}

// expireStale removes tracks not updated within the expiry window and returns
// track_expired alerts for each removed track.
func (t *Tracker) expireStale(now time.Time) []*types.Alert {
	var alerts []*types.Alert
	for id, at := range t.tracks {
		if now.Sub(at.Track.LastSeen) > t.expiry {
			alerts = append(alerts, &types.Alert{
				ID:        fmt.Sprintf("alert-expired-%s", id),
				Severity:  "warning",
				Message:   "track_expired",
				TrackID:   id,
				Timestamp: now,
			})
			// Clean up objectIndex entry for this track.
			for objID, trackID := range t.objectIndex {
				if trackID == id {
					delete(t.objectIndex, objID)
				}
			}
			delete(t.tracks, id)
		}
	}
	return alerts
}

// findNearest returns the nearest ActiveTrack and its distance in metres.
// Returns (nil, 0) if there are no tracks.
func (t *Tracker) findNearest(lat, lon float64) (*ActiveTrack, float64) {
	var nearest *ActiveTrack
	minDist := math.MaxFloat64
	for _, at := range t.tracks {
		d := haversineDistance(lat, lon, at.Track.FusedLat, at.Track.FusedLon)
		if d < minDist {
			minDist = d
			nearest = at
		}
	}
	return nearest, minDist
}

// classify determines the classification for a brand-new track from a single event.
func (t *Tracker) classify(event types.SensorEvent) string {
	if event.Type == types.Drone {
		return "drone"
	}
	if event.Type == types.Radar && event.Altitude >= altitudeAircraftMin {
		return "aircraft"
	}
	if event.Type == types.GPS {
		return "ground"
	}
	if event.Type == types.Thermal {
		return "thermal"
	}
	if event.Type == types.Network {
		return "network"
	}
	return "unknown"
}

// classifyTrack re-classifies after fusion, considering all sources.
func (t *Tracker) classifyTrack(tr types.Track, latest types.SensorEvent) string {
	for _, s := range tr.Sources {
		if s == string(types.Drone) {
			return "drone"
		}
	}
	if latest.Type == types.Radar && latest.Altitude >= altitudeAircraftMin {
		return "aircraft"
	}
	if tr.FusedAltitude >= altitudeAircraftMin {
		return "aircraft"
	}
	return t.classify(latest)
}

// containsSource returns true if s is already in sources.
func containsSource(sources []string, s string) bool {
	for _, src := range sources {
		if src == s {
			return true
		}
	}
	return false
}

// haversineDistance returns the great-circle distance in metres between two
// WGS-84 coordinates.
func haversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6_371_000.0 // metres

	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadius * c
}
