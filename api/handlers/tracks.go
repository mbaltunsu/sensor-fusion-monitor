package handlers

import (
	"net/http"
	"strconv"

	"github.com/sensor-fusion/shared/types"
)

// GetTracks handles GET /api/tracks — returns the latest state of all active tracks.
func GetTracks(q Querier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tracks, err := q.GetActiveTracks(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if tracks == nil {
			tracks = []types.Track{}
		}
		writeJSON(w, http.StatusOK, tracks)
	}
}

// GetTrackHistory handles GET /api/tracks/{id}/history.
func GetTrackHistory(q Querier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing track id"})
			return
		}
		limit := 100
		if l := r.URL.Query().Get("limit"); l != "" {
			if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 1000 {
				limit = n
			}
		}
		history, err := q.GetTrackHistory(r.Context(), id, limit)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if history == nil {
			history = []types.Track{}
		}
		writeJSON(w, http.StatusOK, history)
	}
}
