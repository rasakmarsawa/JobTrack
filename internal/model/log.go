package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidEventType = errors.New("event_type tidak valid")

const (
	EventStatusChange = "STATUS_CHANGE"
	EventInterview    = "INTERVIEW"
	EventNote         = "NOTE"
)

var validEventTypes = map[string]bool{
	EventStatusChange: true,
	EventInterview:    true,
	EventNote:         true,
}

type ApplicationLog struct {
	ID            uuid.UUID  `json:"id"`
	ApplicationID uuid.UUID  `json:"application_id"`
	EventType     string     `json:"event_type"`
	Description   string     `json:"description"`
	ScheduledAt   *time.Time `json:"scheduled_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

func ValidEventType(t string) bool {
	return validEventTypes[t]
}
