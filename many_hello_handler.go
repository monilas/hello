package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

type ManyHelloResponse struct {
	Hellos   []string `json:"hellos"`
	OddCount int      `json:"odd_count"`
}

// manyHelloHandler handles requests for multiple hellos and returns a JSON response with the hellos and the count
// of hellos with an odd number in them.
func (s *Server) manyHelloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	numHellos, err := strconv.Atoi(r.PathValue("count"))
	if err != nil {
		panic("count query parameter must be an integer")
	}

	var hellos []string
	for i := range numHellos {
		hellos = append(hellos, fmt.Sprintf("hello %d", i))
	}

	response := ManyHelloResponse{
		Hellos: hellos,
	}

	response.CountOddHellos()

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, `{"error": "failed to encode response"}`, http.StatusInternalServerError)
		slog.Error("failed to encode response", "error", err)
		return
	}
}

// CountHellos counts the number of hellos with odd numbers in the response and sets the OddCount field.
func (r ManyHelloResponse) CountOddHellos() {
	count := 0
	for _, hello := range r.Hellos {
		splits := strings.Split(hello, " ")
		if len(splits) < 2 {
			continue
		}

		strconv, err := strconv.Atoi(splits[1])
		if err != nil {
			continue
		}

		if strconv%2 != 0 {
			continue
		}

		count++
	}

	r.OddCount = count
}
