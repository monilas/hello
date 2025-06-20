package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type HelloResponse struct {
	Hello string `json:"hello"`
	Count uint8  `json:"count"`
}

// helloHandler handles hellos and increments the hello count for the hello.
func (s *Server) helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	count, err := s.store.IncrementHello(r.PathValue("hello"))
	if err != nil {
		slog.Error("failed to increment hello count", "error", err)
		http.Error(w, `"{"error": "failed to increment hello count"}`, http.StatusInternalServerError)
		return
	}

	resp := HelloResponse{
		Hello: fmt.Sprintf("hello %s", r.PathValue("hello")),
		Count: count,
	}

	s.lastHello = resp.Hello

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode response", "error", err)
		http.Error(w, `{"error": "failed to encode response"}`, http.StatusInternalServerError)
		return
	}
}
