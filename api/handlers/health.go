package handlers

import (
	"net/http"
)

// Health returns a handler that responds with {"status":"ok"}.
func Health() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}
