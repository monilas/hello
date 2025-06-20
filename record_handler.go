package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/monilas/hello/postgres"
)

// RecordRequest is the request body for recording a metric.
type RecordRequest struct {
	DeviceID string  `json:"device_id"`
	Metric   string  `json:"metric"`
	Value    float64 `json:"value"`
}

// recordHandler handles incoming measurements for a device.
func (s *Server) recordHandler(w http.ResponseWriter, r *http.Request) {
	var req RecordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("failed to decode request body", "error", err)
		http.Error(w, `{"error": "failed to decode request body"}`, http.StatusBadRequest)
		return
	}

	state, err := s.store.Get(req.DeviceID)
	if err != nil && !errors.Is(err, postgres.ErrNotFound) {
		slog.Error("failed to get device state", "error", err)
		http.Error(w, `{"error": "failed to get device state"}`, http.StatusInternalServerError)
		return
	}

	if state.Metrics == nil {
		state.Metrics = make(map[string][]postgres.Measurement)
	}

	state.Metrics[req.Metric] = append(state.Metrics[req.Metric], postgres.Measurement{
		Value:     req.Value,
		Timestamp: time.Now(),
	})

	state.UpdateCount++
	state.LastUpdateTime = time.Now()

	if err := s.store.Store(req.DeviceID, state); err != nil {
		slog.Error("failed to store device state", "error", err)
		http.Error(w, `{"error": "failed to store device state"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
