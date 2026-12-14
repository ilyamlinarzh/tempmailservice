package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	kafka "github.com/segmentio/kafka-go"

	"temp-mail/core-service/internal/domain"

	"github.com/google/uuid"
)

type LetterService interface {
	Create(ctx context.Context, letter *domain.Letter) error
}

type Consumer struct {
	reader  *kafka.Reader
	letters LetterService
}

func NewConsumer(
	brokers []string,
	topic string,
	groupID string,
	letters LetterService,
) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       1,
		MaxBytes:       10 * 1024 * 1024,
		CommitInterval: 0,
	})

	return &Consumer{
		reader:  reader,
		letters: letters,
	}
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}

			return fmt.Errorf("fetch kafka message: %w", err)
		}

		var incoming struct {
			MessageID string  `json:"message_id"`
			UserID    string  `json:"user_id"`
			Email     string  `json:"email"`
			From      *string `json:"from"`
			Title     *string `json:"title"`
			Letter    *string `json:"letter"`
			Files     *string `json:"files"`
		}

		if err := json.Unmarshal(message.Value, &incoming); err != nil {
			return fmt.Errorf("decode kafka message: %w", err)
		}

		messageID, err := uuid.Parse(incoming.MessageID)
		if err != nil {
			return fmt.Errorf("parse message id: %w", err)
		}

		userID, err := uuid.Parse(incoming.UserID)
		if err != nil {
			return fmt.Errorf("parse user id: %w", err)
		}

		letter := &domain.Letter{
			MessageID: messageID,
			UserID:    userID,
			Email:     incoming.Email,
			From:      incoming.From,
			Title:     incoming.Title,
			Body:      incoming.Letter,
			Files:     incoming.Files,
		}

		if err := c.letters.Create(ctx, letter); err != nil {
			return fmt.Errorf("save incoming letter: %w", err)
		}

		if err := c.reader.CommitMessages(ctx, message); err != nil {
			return fmt.Errorf("commit kafka message: %w", err)
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
