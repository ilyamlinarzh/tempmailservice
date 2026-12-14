package domain

import "time"

type IncomingLetter struct {
	MessageID string    `json:"message_id"`
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	From      *string   `json:"from"`
	Title     *string   `json:"title"`
	Letter    *string   `json:"letter"`
	Files     *string   `json:"files"`
	CreatedAt time.Time `json:"created_at"`
}
