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
	defaultExpiry          = 30 * time.Second

	// Altitude thresholds for classification.
	altitudeDroneMax    = 1000.0 // metres — below this may be a drone
	altitudeAircraftMin = 1000.0 // metres — above this is aircraft
)

// ActiveTrack holds a fused Track together with its Kalman state.
type ActiveTrack struct {
	Track  types.Track
	Kalman *KalmanFilter
}

// Tracker fuses incoming SensorEvents into Tracks using nearest-neighbour
// data association and Bayesian confidence fusion.
type Tracker struct {
	mu        sync.RWMutex
	tracks    map[string]*ActiveTrack
	threshold float64       // merge radius in metres
	expiry    time.Duration // how long without an update before a track expires
}

// NewTracker creates a Tracker with default threshold (100 m) and expiry (30 s).
func NewTracker() *Tracker {
	return NewTrackerWithOptions(defaultThresholdMeters, defaultExpiry)
}

// NewTrackerWithOptions creates a Tracker with custom threshold and expiry.
func NewTrackerWithOptions(thresholdMeters float64, expiry time.Duration) *Tracker {
	return &Tracker{
		tracks:    make(map[string]*ActiveTrack),
		threshold: thresholdMeters,
		expiry:    expiry,
	}
}

// ProcessEvent associates the event with an existing track or creates a new one.
// It returns the updated/created Track and any Alerts generated.
func (t *Tracker) ProcessEvent(event types.SensorEvent) (*types.Track, []*types.Alert) {
	t.mu.Lock()
	defer t.mu.Unlock()

	alerts := t.expireStale(event.Timestamp)

	nearest, dist := t.findNearest(event.Lat, event.Lon)

	var at *ActiveTrack
	if nearest != nil && dist <= t.threshold {
		// Fuse into existing track.
		at = nearest
		at.Kalman.Update(event.Lat, event.Lon, event.Timestamp)
		at.Track = t.fuseTrack(at, event)
	} else {
		// Create new track.
		id := fmt.Sprintf("track-%s", event.ID)
		kf := NewKalmanFilter(event.Lat, event.Lon, event.Timestamp)
		newTrack := types.Track{
			ID:             id,
			Sources:        []string{string(event.Type)},
			FusedLat:       event.Lat,
			FusedLon:       event.Lon,
			FusedAltitude:  event.Altitude,
			Confidence:     event.Confidence,
			Classification: classify(event),
			LastSeen:       event.Timestamp,
			KalmanState:    kf.GetState(),
		}
		at = &ActiveTrack{Track: newTrack, Kalman: kf}
		t.tracks[id] = at

		alerts = append(alerts, &types.Alert{
			ID:        fmt.Sprintf("alert-new-%s", id),
			Severity:  "info",
			Message:   "new_track",
			TrackID:   id,
			Timestamp: event.Timestamp,
		})
	}

	result := at.Track
	return &result, alerts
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

// fuseTrack merges a new SensorEvent into an existing ActiveTrack and returns
// the updated Track.
func (t *Tracker) fuseTrack(at *ActiveTrack, event types.SensorEvent) types.Track {
	tr := at.Track

	// Merge source list (deduplicate).
	src := string(event.Type)
	found := false
	for _, s := range tr.Sources {
		if s == src {
			found = true
			break
		}
	}
	if !found {
		tr.Sources = append(tr.Sources, src)
	}

	// Bayesian confidence fusion: c_fused = 1 - product(1 - ci)
	tr.Confidence = 1 - (1-tr.Confidence)*(1-event.Confidence)

	// Update position from Kalman state.
	state := at.Kalman.GetState()
	tr.FusedLat = state[0]
	tr.FusedLon = state[1]
	if event.Altitude > 0 {
		tr.FusedAltitude = event.Altitude
	}

	tr.Classification = classifyTrack(tr, event)
	tr.LastSeen = event.Timestamp
	tr.KalmanState = state

	return tr
}

// expireStale removes tracks not updated within the expiry window and returns
// track_expired alerts for each removed track.
func (t *Tracker) expireStale(now time.Time) []*types.Alert {
	var alerts []*types.Alert
	for id, at := range t.tracks {
		if now.Sub(at.Track.LastSeen) > t.expiry {
			alerts = append(alerts, &types.Alert{
				ID:        fmt.Sprintf("alert-expired-%s", id),
				Severity:  "info",
				Message:   "track_expired",
				TrackID:   id,
				Timestamp: now,
			})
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
func classify(event types.SensorEvent) string {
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
func classifyTrack(tr types.Track, latest types.SensorEvent) string {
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
	return classify(latest)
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
