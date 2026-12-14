package domain

import (
	"time"

	"github.com/google/uuid"
)

type Letter struct {
	ID        uuid.UUID
	MessageID uuid.UUID
	UserID    uuid.UUID
	Email     string
	From      *string
	Title     *string
	Body      *string
	Files     *string
	CreatedAt time.Time
}
