package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/monilas/hello/postgres"
)

type fakeStore struct {
	state    postgres.State
	getErr   error
	storedID string
}

func (s *fakeStore) Get(string) (postgres.State, error) {
	return s.state, s.getErr
}

func (s *fakeStore) Store(deviceID string, state postgres.State) error {
	s.storedID = deviceID
	s.state = state
	return nil
}

func TestStateHandlerReturnsNotFoundForMissingDevice(t *testing.T) {
	server := NewServer(&fakeStore{getErr: postgres.ErrNotFound}, ":0")
	req := httptest.NewRequest(http.MethodGet, "/state/missing", nil)
	res := httptest.NewRecorder()

	server.Handler.ServeHTTP(res, req)

	if res.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusNotFound)
	}
}

func TestStateHandlerReturnsInternalServerErrorForStoreFailure(t *testing.T) {
	server := NewServer(&fakeStore{getErr: errors.New("database unavailable")}, ":0")
	req := httptest.NewRequest(http.MethodGet, "/state/device-1", nil)
	res := httptest.NewRecorder()

	server.Handler.ServeHTTP(res, req)

	if res.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusInternalServerError)
	}
}
