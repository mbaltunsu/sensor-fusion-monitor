package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/sensor-fusion/api/db"
	"github.com/sensor-fusion/shared/types"
)

// Querier is the read-only DB interface consumed by all handlers.
// The concrete implementation is *db.Queries; tests provide a stub.
type Querier interface {
	GetActiveTracks(ctx context.Context) ([]types.Track, error)
	GetTrackHistory(ctx context.Context, trackID string, limit int) ([]types.Track, error)
	GetRecentAlerts(ctx context.Context, limit, offset int) ([]types.Alert, error)
	GetSensorStatus(ctx context.Context) ([]db.SensorStatus, error)
	GetTimeline(ctx context.Context, minutes int) ([]db.TimelineEvent, error)
}

// writeJSON sets CORS + Content-Type headers and encodes v as JSON.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}
