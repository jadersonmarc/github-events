package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jadersonmarc/github-events/internal/client"
)

type eventService struct {
	client client.Client
}

func NewEventService(client client.Client) EventService {
	return &eventService{client: client}
}

func (e *eventService) Get(ctx context.Context) ([]EventResponse, error) { // Note o []
	resp, err := e.client.GetEvents(ctx)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var events []EventResponse
	err = json.NewDecoder(resp.Body).Decode(&events)
	if err != nil {
		return nil, fmt.Errorf("erro ao decodificar json: %w", err)
	}

	return events, nil
}
