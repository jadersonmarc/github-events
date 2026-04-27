package service

import (
	"context"
	"time"
)

type EventService interface {
	Get(ctx context.Context) ([]EventResponse, error)
}

type EventResponse struct {
	ID        string       `json:"id"`
	Type      string       `json:"type"`
	Actor     EventActor   `json:"actor"`
	Repo      EventRepo    `json:"repo"`
	Payload   EventPayload `json:"payload"`
	Public    bool         `json:"public"`
	CreatedAt time.Time    `json:"created_at"`
}

type EventActor struct {
	ID           int    `json:"id"`
	Login        string `json:"login"`
	DisplayLogin string `json:"display_login"`
	GravatarID   string `json:"gravatar_id"`
	URL          string `json:"url"`
	AvatarURL    string `json:"avatar_url"`
}

type EventRepo struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type EventPayload struct {
	Ref          string `json:"ref"`
	RefType      string `json:"ref_type"`
	MasterBranch string `json:"master_branch"`
	Description  string `json:"description"`
	PushID       int64  `json:"push_id"` // Note que payloads variam muito por tipo de evento
}
