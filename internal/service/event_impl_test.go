package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jadersonmarc/github-events/internal/client"
)

func TestEventService_Get(t *testing.T) {
	// Create a test server that returns sample events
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

	// Create client pointing to test server
	c := &client.Client{
		HTTPClient: &http.Client{},
		BaseURL:    server.URL,
	}

	svc := NewEventService(*c)

	events, err := svc.Get(context.Background())
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}

	if len(events) != 1 {
		t.Errorf("Expected 1 event, got %d", len(events))
	}

	if events[0].ID != "1" {
		t.Errorf("Expected event ID '1', got %s", events[0].ID)
	}

	if events[0].Type != "PushEvent" {
		t.Errorf("Expected event type 'PushEvent', got %s", events[0].Type)
	}
}
