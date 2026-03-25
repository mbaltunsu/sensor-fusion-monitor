package handlers

import (
	"net/http"
	"strconv"

	"github.com/sensor-fusion/shared/types"
)

// GetAlerts handles GET /api/alerts with optional limit/offset query params.
func GetAlerts(q Querier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := 50
		offset := 0

		if l := r.URL.Query().Get("limit"); l != "" {
			if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 500 {
				limit = n
			}
		}
		if o := r.URL.Query().Get("offset"); o != "" {
			if n, err := strconv.Atoi(o); err == nil && n >= 0 {
				offset = n
			}
		}

		alerts, err := q.GetRecentAlerts(r.Context(), limit, offset)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if alerts == nil {
			alerts = []types.Alert{}
		}
		writeJSON(w, http.StatusOK, alerts)
	}
}
