package handlers

import (
	"net/http"

	"github.com/sensor-fusion/api/db"
)

// GetSensorStatus handles GET /api/sensors/status.
func GetSensorStatus(q Querier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		statuses, err := q.GetSensorStatus(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if statuses == nil {
			statuses = []db.SensorStatus{}
		}
		writeJSON(w, http.StatusOK, statuses)
	}
}
