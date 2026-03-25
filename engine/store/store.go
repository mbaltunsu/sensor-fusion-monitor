package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sensor-fusion/shared/types"
)

// Store wraps a pgxpool.Pool and exposes insert methods for each table.
type Store struct {
	pool *pgxpool.Pool
}

// New creates a connection pool to the given PostgreSQL/TimescaleDB connection string.
func New(connStr string) (*Store, error) {
	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return nil, fmt.Errorf("store: create pool: %w", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, fmt.Errorf("store: ping: %w", err)
	}
	return &Store{pool: pool}, nil
}

// Close releases all connections in the pool.
func (s *Store) Close() {
	s.pool.Close()
}

// Pool returns the underlying pgxpool.Pool, intended for use in integration tests.
func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

// InsertSensorEvent persists a raw SensorEvent into the sensor_events hypertable.
func (s *Store) InsertSensorEvent(ctx context.Context, e types.SensorEvent) error {
	const q = `INSERT INTO sensor_events (time, id, object_id, type, lat, lon, altitude, confidence, payload)
	           VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := s.pool.Exec(ctx, q,
		e.Timestamp,
		e.ID,
		e.ObjectID,
		string(e.Type),
		e.Lat,
		e.Lon,
		e.Altitude,
		e.Confidence,
		e.Payload,
	)
	if err != nil {
		return fmt.Errorf("store: insert sensor event %s: %w", e.ID, err)
	}
	return nil
}

// InsertTrack persists a fused Track into the fused_tracks hypertable.
func (s *Store) InsertTrack(ctx context.Context, t types.Track) error {
	const q = `INSERT INTO fused_tracks
	           (time, track_id, object_id, label, fused_lat, fused_lon, fused_altitude, heading, speed, confidence, classification, sources, kalman_state)
	           VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`

	kalmanJSON, err := json.Marshal(t.KalmanState)
	if err != nil {
		return fmt.Errorf("store: marshal kalman state for track %s: %w", t.ID, err)
	}

	// Derive object_id from label (label is set to ObjectID at track creation).
	_, err = s.pool.Exec(ctx, q,
		t.LastSeen,
		t.ID,
		t.Label, // label holds the ObjectID value
		t.Label,
		t.FusedLat,
		t.FusedLon,
		t.FusedAltitude,
		t.Heading,
		t.Speed,
		t.Confidence,
		t.Classification,
		t.Sources,
		kalmanJSON,
	)
	if err != nil {
		return fmt.Errorf("store: insert track %s: %w", t.ID, err)
	}
	return nil
}

// InsertAlert persists an Alert into the alerts hypertable.
func (s *Store) InsertAlert(ctx context.Context, a types.Alert) error {
	const q = `INSERT INTO alerts (time, id, severity, message, track_id)
	           VALUES ($1, $2, $3, $4, $5)`

	_, err := s.pool.Exec(ctx, q,
		a.Timestamp,
		a.ID,
		a.Severity,
		a.Message,
		a.TrackID,
	)
	if err != nil {
		return fmt.Errorf("store: insert alert %s: %w", a.ID, err)
	}
	return nil
}
