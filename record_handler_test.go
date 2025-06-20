package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/monilas/hello/postgres"
)

func TestRecordHandlerCreatesStateForMissingDevice(t *testing.T) {
	store := &fakeStore{getErr: postgres.ErrNotFound}
	server := NewServer(store, ":0")
	req := httptest.NewRequest(http.MethodPost, "/record", strings.NewReader(`{
		"device_id": "device-1",
		"metric": "temperature",
		"value": 21.5
	}`))
	res := httptest.NewRecorder()

	server.Handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	if store.storedID != "device-1" {
		t.Fatalf("stored device ID = %q, want %q", store.storedID, "device-1")
	}
	if got := store.state.Metrics["temperature"]; len(got) != 1 || got[0].Value != 21.5 {
		t.Fatalf("stored measurements = %#v, want one measurement with value 21.5", got)
	}
}
