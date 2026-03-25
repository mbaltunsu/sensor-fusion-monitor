package handlers

import (
	"net/http"
	"strconv"

	"github.com/sensor-fusion/api/db"
)

// GetTimeline handles GET /api/events/timeline.
// Accepts optional ?minutes=N query param (default 5, max 60).
func GetTimeline(q Querier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		minutes := 5
		if m := r.URL.Query().Get("minutes"); m != "" {
			if n, err := strconv.Atoi(m); err == nil && n > 0 && n <= 60 {
				minutes = n
			}
		}

		events, err := q.GetTimeline(r.Context(), minutes)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if events == nil {
			events = []db.TimelineEvent{}
		}
		writeJSON(w, http.StatusOK, events)
	}
}
