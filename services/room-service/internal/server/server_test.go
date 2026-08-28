package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/local-room-booking/room-service/internal/config"
)

func TestHealth(t *testing.T) {
	server := New(config.Config{Port: "8082"}, nil, nil)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/health", nil)

	server.engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
}
