package models

import "time"

type WebhookPayload struct {
	Event string `json:"event"`
	Data  struct {
		ID              int       `json:"id"`
		Title           string    `json:"title"`
		Date            time.Time `json:"date"`
	} `json:"data"`
}

type Notification struct {
	ID        int       `json:"id"`
	Event     string    `json:"event"`
	EventID   int       `json:"eventId"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
}

type Event struct {
	ID              int       `json:"id"`
	Title           string    `json:"title"`
	Category        string    `json:"category"`
	Date            time.Time `json:"date"`
	MaxParticipants int       `json:"maxParticipants"`
}

type EventStats struct {
	EventID int    `json:"eventId"`
	Title   string `json:"title"`
	Count   int    `json:"count"`
}

type CategoryStats struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

type RFC7807Error struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail"`
	Instance string `json:"instance"`
}
