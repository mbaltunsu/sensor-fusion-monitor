package db

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sensor-fusion/shared/types"
)

// SensorStatus summarises recent activity for a single sensor type.
type SensorStatus struct {
	Type          string    `json:"type"`
	AvgConfidence float64   `json:"avg_confidence"`
	LastSeen      time.Time `json:"last_seen"`
}

// TimelineEvent is a lightweight event entry for the UI timeline view.
type TimelineEvent struct {
	Time string `json:"time"`
	Type string `json:"type"`
	ID   string `json:"id"`
}

// Queries wraps a pgxpool and exposes read-only query methods for the API.
type Queries struct {
	pool *pgxpool.Pool
}

// New creates a connection pool and pings the database.
func New(connStr string) (*Queries, error) {
	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return nil, fmt.Errorf("db: create pool: %w", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: ping: %w", err)
	}
	return &Queries{pool: pool}, nil
}

// Close releases all connections in the pool.
func (q *Queries) Close() {
	q.pool.Close()
}

// GetActiveTracks returns the most recent track row per track_id.
func (q *Queries) GetActiveTracks(ctx context.Context) ([]types.Track, error) {
	const query = `
		SELECT DISTINCT ON (track_id)
			track_id, fused_lat, fused_lon, fused_altitude,
			heading, speed, confidence, classification, sources, kalman_state, time
		FROM fused_tracks
		ORDER BY track_id, time DESC`

	rows, err := q.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("db: get active tracks: %w", err)
	}
	defer rows.Close()

	var tracks []types.Track
	for rows.Next() {
		var t types.Track
		var sourcesJSON, kalmanJSON []byte
		if err := rows.Scan(
			&t.ID, &t.FusedLat, &t.FusedLon, &t.FusedAltitude,
			&t.Heading, &t.Speed, &t.Confidence, &t.Classification,
			&sourcesJSON, &kalmanJSON, &t.LastSeen,
		); err != nil {
			return nil, fmt.Errorf("db: scan active track: %w", err)
		}
		if err := json.Unmarshal(sourcesJSON, &t.Sources); err != nil {
			return nil, fmt.Errorf("db: unmarshal sources for track %s: %w", t.ID, err)
		}
		if len(kalmanJSON) > 0 {
			if err := json.Unmarshal(kalmanJSON, &t.KalmanState); err != nil {
				return nil, fmt.Errorf("db: unmarshal kalman state for track %s: %w", t.ID, err)
			}
		}
		tracks = append(tracks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: iterate active tracks: %w", err)
	}
	return tracks, nil
}

// GetTrackHistory returns the last `limit` rows for a given track_id.
func (q *Queries) GetTrackHistory(ctx context.Context, trackID string, limit int) ([]types.Track, error) {
	const query = `
		SELECT track_id, fused_lat, fused_lon, fused_altitude,
		       heading, speed, confidence, classification, sources, kalman_state, time
		FROM fused_tracks
		WHERE track_id = $1
		ORDER BY time DESC
		LIMIT $2`

	rows, err := q.pool.Query(ctx, query, trackID, limit)
	if err != nil {
		return nil, fmt.Errorf("db: get track history %s: %w", trackID, err)
	}
	defer rows.Close()

	var tracks []types.Track
	for rows.Next() {
		var t types.Track
		var sourcesJSON, kalmanJSON []byte
		if err := rows.Scan(
			&t.ID, &t.FusedLat, &t.FusedLon, &t.FusedAltitude,
			&t.Heading, &t.Speed, &t.Confidence, &t.Classification,
			&sourcesJSON, &kalmanJSON, &t.LastSeen,
		); err != nil {
			return nil, fmt.Errorf("db: scan track history row: %w", err)
		}
		if err := json.Unmarshal(sourcesJSON, &t.Sources); err != nil {
			return nil, fmt.Errorf("db: unmarshal sources for track %s: %w", t.ID, err)
		}
		if len(kalmanJSON) > 0 {
			if err := json.Unmarshal(kalmanJSON, &t.KalmanState); err != nil {
				return nil, fmt.Errorf("db: unmarshal kalman for track %s: %w", t.ID, err)
			}
		}
		tracks = append(tracks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: iterate track history: %w", err)
	}
	return tracks, nil
}

// GetRecentAlerts returns paginated alerts ordered by time descending.
func (q *Queries) GetRecentAlerts(ctx context.Context, limit, offset int) ([]types.Alert, error) {
	const query = `
		SELECT id, severity, message, track_id, time
		FROM alerts
		ORDER BY time DESC
		LIMIT $1 OFFSET $2`

	rows, err := q.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("db: get recent alerts: %w", err)
	}
	defer rows.Close()

	var alerts []types.Alert
	for rows.Next() {
		var a types.Alert
		if err := rows.Scan(&a.ID, &a.Severity, &a.Message, &a.TrackID, &a.Timestamp); err != nil {
			return nil, fmt.Errorf("db: scan alert row: %w", err)
		}
		alerts = append(alerts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: iterate alerts: %w", err)
	}
	return alerts, nil
}

// GetSensorStatus returns per-type aggregates over the last minute.
func (q *Queries) GetSensorStatus(ctx context.Context) ([]SensorStatus, error) {
	const query = `
		SELECT type, AVG(confidence), MAX(time)
		FROM sensor_events
		WHERE time > now() - INTERVAL '1 minute'
		GROUP BY type`

	rows, err := q.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("db: get sensor status: %w", err)
	}
	defer rows.Close()

	var statuses []SensorStatus
	for rows.Next() {
		var s SensorStatus
		if err := rows.Scan(&s.Type, &s.AvgConfidence, &s.LastSeen); err != nil {
			return nil, fmt.Errorf("db: scan sensor status row: %w", err)
		}
		statuses = append(statuses, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: iterate sensor statuses: %w", err)
	}
	return statuses, nil
}

// GetTimeline returns recent sensor events ordered by time descending.
func (q *Queries) GetTimeline(ctx context.Context, minutes int) ([]TimelineEvent, error) {
	const query = `
		SELECT time, type, id
		FROM sensor_events
		WHERE time > now() - ($1 * INTERVAL '1 minute')
		ORDER BY time DESC
		LIMIT 200`

	rows, err := q.pool.Query(ctx, query, minutes)
	if err != nil {
		return nil, fmt.Errorf("db: get timeline: %w", err)
	}
	defer rows.Close()

	var events []TimelineEvent
	for rows.Next() {
		var e TimelineEvent
		var t time.Time
		if err := rows.Scan(&t, &e.Type, &e.ID); err != nil {
			return nil, fmt.Errorf("db: scan timeline row: %w", err)
		}
		e.Time = t.UTC().Format(time.RFC3339)
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: iterate timeline: %w", err)
	}
	return events, nil
}
