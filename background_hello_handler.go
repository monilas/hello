package main

import (
	"log/slog"
	"net/http"
	"time"
)

// background_hello_handler starts a background task that continously increments a hello count.
func (s *Server) background_hello_handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	go func() {
		for {
			count, err := s.store.IncrementHello(r.PathValue("hello"))
			if err != nil {
				return
			}

			slog.Info("background hello incremented", "hello", r.PathValue("hello"), "count", count)
			time.Sleep(time.Second * 5)
		}
	}()

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"message": "hello increment started"}`))
}
