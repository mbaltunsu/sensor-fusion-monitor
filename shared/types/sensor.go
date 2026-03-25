package types

import (
	"encoding/json"
	"time"
)

// SensorType identifies the source category of a sensor event.
type SensorType string

const (
	GPS     SensorType = "gps"
	Radar   SensorType = "radar"
	Drone   SensorType = "drone"
	Network SensorType = "network"
	Thermal SensorType = "thermal"
)

// SensorEvent is the raw event published to Kafka topic sensor.raw.
type SensorEvent struct {
	ID         string          `json:"id"`
	ObjectID   string          `json:"object_id,omitempty"`
	Type       SensorType      `json:"type"`
	Timestamp  time.Time       `json:"timestamp"`
	Lat        float64         `json:"lat"`
	Lon        float64         `json:"lon"`
	Altitude   float64         `json:"altitude,omitempty"`
	Confidence float64         `json:"confidence"`
	Payload    json.RawMessage `json:"payload,omitempty"`
}

// Track is the fused object published to Kafka topic sensor.fused and stored in TimescaleDB.
type Track struct {
	ID             string    `json:"id"`
	Label          string    `json:"label,omitempty"`
	Sources        []string  `json:"sources"`
	FusedLat       float64   `json:"fused_lat"`
	FusedLon       float64   `json:"fused_lon"`
	FusedAltitude  float64   `json:"fused_altitude"`
	Confidence     float64   `json:"confidence"`
	Heading        float64   `json:"heading"`
	Speed          float64   `json:"speed"`
	Classification string    `json:"classification"`
	LastSeen       time.Time `json:"last_seen"`
	KalmanState    []float64 `json:"kalman_state,omitempty"`
}

// Alert is an anomaly or operational warning associated with a Track.
type Alert struct {
	ID        string    `json:"id"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
	TrackID   string    `json:"track_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// WSEnvelope wraps any payload sent over the WebSocket connection.
type WSEnvelope struct {
	Type      string          `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
}
