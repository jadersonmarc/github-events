package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jadersonmarc/github-events/internal/client"
	"github.com/jadersonmarc/github-events/internal/service"
)

func TestEventHandler_GetEvents(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create a mock service
	// Since service depends on client, we'll create a test server for the client
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[
			{
				"id": "1",
				"type": "PushEvent",
				"actor": {"id": 1, "login": "testuser"},
				"repo": {"id": 1, "name": "testrepo"},
				"payload": {"ref": "refs/heads/main"},
				"public": true,
				"created_at": "2023-01-01T00:00:00Z"
			}
		]`))
	}))
	defer server.Close()

	c := client.Client{
		HTTPClient: &http.Client{},
		BaseURL:    server.URL,
	}

	svc := service.NewEventService(c)
	h := NewEventHandler(svc)

	// Create a test router
	r := gin.Default()
	r.GET("/events", h.GetEvents)

	// Create a test request
	req, _ := http.NewRequest(http.MethodGet, "/events", nil)
	w := httptest.NewRecorder()

	// Perform the request
	r.ServeHTTP(w, req)

	// Check the response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var events []service.EventResponse
	err := json.Unmarshal(w.Body.Bytes(), &events)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(events) != 1 {
		t.Errorf("Expected 1 event, got %d", len(events))
	}

	if events[0].ID != "1" {
		t.Errorf("Expected event ID '1', got %s", events[0].ID)
	}
}
