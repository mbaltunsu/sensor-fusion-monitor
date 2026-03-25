package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sensor-fusion/api/db"
	"github.com/sensor-fusion/api/handlers"
	"github.com/sensor-fusion/shared/types"
)

// stubQueries satisfies the handlers.Querier interface with in-memory data.
type stubQueries struct {
	tracks   []types.Track
	alerts   []types.Alert
	statuses []db.SensorStatus
	timeline []db.TimelineEvent
}

func (s *stubQueries) GetActiveTracks(_ context.Context) ([]types.Track, error) {
	return s.tracks, nil
}

func (s *stubQueries) GetTrackHistory(_ context.Context, _ string, _ int) ([]types.Track, error) {
	return s.tracks, nil
}

func (s *stubQueries) GetRecentAlerts(_ context.Context, _, _ int) ([]types.Alert, error) {
	return s.alerts, nil
}

func (s *stubQueries) GetSensorStatus(_ context.Context) ([]db.SensorStatus, error) {
	return s.statuses, nil
}

func (s *stubQueries) GetTimeline(_ context.Context, _ int) ([]db.TimelineEvent, error) {
	return s.timeline, nil
}

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()

	handlers.Health()(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("want status=ok, got %q", body["status"])
	}
}

func TestGetTracks_EmptySlice(t *testing.T) {
	q := &stubQueries{}
	req := httptest.NewRequest(http.MethodGet, "/api/tracks", nil)
	w := httptest.NewRecorder()

	handlers.GetTracks(q)(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var body []types.Track
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON array: %v", err)
	}
	if len(body) != 0 {
		t.Errorf("want empty array, got %d items", len(body))
	}
}

func TestGetTracks_WithData(t *testing.T) {
	q := &stubQueries{
		tracks: []types.Track{
			{
				ID:       "track-1",
				FusedLat: 35.0,
				FusedLon: -117.0,
				Sources:  []string{"gps"},
				LastSeen: time.Now().UTC(),
			},
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/tracks", nil)
	w := httptest.NewRecorder()

	handlers.GetTracks(q)(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var body []types.Track
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if len(body) != 1 {
		t.Fatalf("want 1 track, got %d", len(body))
	}
	if body[0].ID != "track-1" {
		t.Errorf("want track-1, got %q", body[0].ID)
	}
}

func TestGetAlerts_ReturnsArray(t *testing.T) {
	q := &stubQueries{
		alerts: []types.Alert{
			{ID: "alert-1", Severity: "high", Message: "test", Timestamp: time.Now().UTC()},
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/alerts", nil)
	w := httptest.NewRecorder()

	handlers.GetAlerts(q)(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var body []types.Alert
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if len(body) != 1 {
		t.Errorf("want 1 alert, got %d", len(body))
	}
}

func TestGetSensorStatus_ReturnsArray(t *testing.T) {
	q := &stubQueries{
		statuses: []db.SensorStatus{
			{Type: "gps", AvgConfidence: 0.9, LastSeen: time.Now().UTC()},
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/sensors/status", nil)
	w := httptest.NewRecorder()

	handlers.GetSensorStatus(q)(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var body []db.SensorStatus
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if len(body) != 1 {
		t.Errorf("want 1 status, got %d", len(body))
	}
	if body[0].Type != "gps" {
		t.Errorf("want gps, got %q", body[0].Type)
	}
}

func TestGetTimeline_ReturnsArray(t *testing.T) {
	q := &stubQueries{
		timeline: []db.TimelineEvent{
			{Time: time.Now().UTC().Format(time.RFC3339), Type: "gps", ID: "evt-1"},
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/events/timeline", nil)
	w := httptest.NewRecorder()

	handlers.GetTimeline(q)(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	var body []db.TimelineEvent
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if len(body) != 1 {
		t.Errorf("want 1 event, got %d", len(body))
	}
}

func TestCORSHeaders(t *testing.T) {
	q := &stubQueries{}
	req := httptest.NewRequest(http.MethodGet, "/api/tracks", nil)
	w := httptest.NewRecorder()

	handlers.GetTracks(q)(w, req)

	origin := w.Header().Get("Access-Control-Allow-Origin")
	if origin != "*" {
		t.Errorf("want Access-Control-Allow-Origin=*, got %q", origin)
	}
}

func TestContentTypeJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()

	handlers.Health()(w, req)

	ct := w.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("want Content-Type=application/json, got %q", ct)
	}
}
