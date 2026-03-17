package main

import "net/http"

// channelHelloHandler handles requests for a channel and increments the hello count for each hello.
func (s *Server) channelHelloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	hellos := make(chan string)

	go func() {
		for {
			hellos <- "hello"
		}
	}()

	for range hellos {
		count, err := s.store.IncrementHello(r.PathValue("hello"))
		if err != nil {
			http.Error(w, `{"error": "failed to increment hello count"}`, http.StatusInternalServerError)
			return
		}

		if count > 10 {
			close(hellos)
		}
	}
}
