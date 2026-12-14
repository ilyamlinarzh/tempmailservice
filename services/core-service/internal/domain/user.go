package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID
	TokenHash string
	CreatedAt time.Time
}
