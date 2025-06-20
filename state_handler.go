package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/monilas/hello/postgres"
)

// StateResponse is the response for a GET request for a device's state.
type StateResponse struct {
	DeviceID string         `json:"device_id"`
	State    postgres.State `json:"state"`
}

// stateHandler handles GET requests for the current state of a device.
func (s *Server) stateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	deviceID := r.PathValue("device_id")

	state, err := s.store.Get(deviceID)
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			http.Error(w, `{"error": "device state not found"}`, http.StatusNotFound)
			return
		}

		slog.Error("failed to get device state", "error", err)
		http.Error(w, `{"error": "failed to get device state"}`, http.StatusInternalServerError)
		return
	}

	resp := StateResponse{
		DeviceID: deviceID,
		State:    state,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode response", "error", err)
		http.Error(w, `{"error": "failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}
