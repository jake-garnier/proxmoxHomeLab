package handler

import (
	"encoding/json"
	"net/http"
)

// SystemHandler returns the full system metrics as JSON.
func SystemHandler(w http.ResponseWriter, r *http.Request, state *MetricsState) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !state.Ready() {
		http.Error(w, "No metrics collected yet", http.StatusServiceUnavailable)
		return
	}

	snapshot := state.GetSnapshot()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	json.NewEncoder(w).Encode(snapshot)
}
