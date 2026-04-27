package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClient(t *testing.T) {
	c := NewClient()
	if c == nil {
		t.Fatal("NewClient returned nil")
	}
	if c.BaseURL != "https://api.github.com/users/jadersonmarc/events" {
		t.Errorf("Expected baseURL to be 'https://api.github.com/users/jadersonmarc/events', got %s", c.BaseURL)
	}
	if c.HTTPClient == nil {
		t.Error("httpClient should not be nil")
	}
}

func TestClient_GetEvents(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Expected GET request, got %s", r.Method)
		}
		if r.Header.Get("User-Agent") != "go-github-events-app" {
			t.Errorf("Expected User-Agent 'go-github-events-app', got %s", r.Header.Get("User-Agent"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id": "1", "type": "PushEvent"}]`))
	}))
	defer server.Close()

	// Create client with test server URL
	c := &Client{
		HTTPClient: &http.Client{},
		BaseURL:    server.URL,
	}

	resp, err := c.GetEvents(context.Background())
	if err != nil {
		t.Fatalf("GetEvents returned error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}
