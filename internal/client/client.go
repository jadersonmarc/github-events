package client

import (
	"context"
	"fmt"
	"net/http"
)

type Client struct {
	HTTPClient *http.Client
	BaseURL    string
}

func NewClient() *Client {
	return &Client{
		HTTPClient: &http.Client{},
		BaseURL:    "https://api.github.com/users/jadersonmarc/events",
	}
}

func (c *Client) GetEvents(ctx context.Context) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL, nil)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição: %w", err)
	}

	// O GitHub às vezes exige User-Agent em chamadas programáticas
	req.Header.Set("User-Agent", "go-github-events-app")

	return c.HTTPClient.Do(req)
}
