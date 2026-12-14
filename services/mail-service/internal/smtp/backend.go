package smtp

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/mail"
	"strings"
	"time"

	gosmtp "github.com/emersion/go-smtp"
	"github.com/google/uuid"

	"temp-mail/mail-service/internal/domain"
)

type RecipientValidator interface {
	ValidateRecipient(ctx context.Context, email string) (string, bool, error)
}

type LetterPublisher interface {
	Publish(ctx context.Context, letter *domain.IncomingLetter) error
}

type Backend struct {
	validator RecipientValidator
	publisher LetterPublisher
}

func NewBackend(
	validator RecipientValidator,
	publisher LetterPublisher,
) *Backend {
	return &Backend{
		validator: validator,
		publisher: publisher,
	}
}

func (b *Backend) NewSession(c *gosmtp.Conn) (gosmtp.Session, error) {
	return &Session{
		validator: b.validator,
		publisher: b.publisher,
	}, nil
}

type Session struct {
	validator RecipientValidator
	publisher LetterPublisher

	sender  string
	email   string
	userID  string
	rcptSet bool
}

func (s *Session) Mail(from string, opts *gosmtp.MailOptions) error {
	s.sender = from
	return nil
}

func (s *Session) Rcpt(to string, opts *gosmtp.RcptOptions) error {
	if s.rcptSet {
		return fmt.Errorf("only one recipient is allowed")
	}

	address, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("invalid recipient address")
	}

	email := strings.ToLower(strings.TrimSpace(address.Address))

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	userID, active, err := s.validator.ValidateRecipient(ctx, email)
	if err != nil {
		return fmt.Errorf("validate recipient: %w", err)
	}

	if !active {
		return fmt.Errorf("recipient is not active")
	}

	s.email = email
	s.userID = userID
	s.rcptSet = true

	return nil
}

func (s *Session) Data(r io.Reader) error {
	if !s.rcptSet {
		return fmt.Errorf("recipient is not set")
	}

	message, err := mail.ReadMessage(r)
	if err != nil {
		return fmt.Errorf("parse email message: %w", err)
	}

	body, err := io.ReadAll(message.Body)
	if err != nil {
		return fmt.Errorf("read email body: %w", err)
	}

	var title *string
	if subject := message.Header.Get("Subject"); subject != "" {
		decoded, err := new(mime.WordDecoder).DecodeHeader(subject)
		if err == nil {
			subject = decoded
		}
		title = &subject
	}

	letterBody := string(body)

	var from *string

	if fromHeader := message.Header.Get("From"); fromHeader != "" {
		if address, err := mail.ParseAddress(fromHeader); err == nil {
			value := address.String()
			from = &value
		}
	}

	letter := &domain.IncomingLetter{
		MessageID: uuid.NewString(),
		UserID:    s.userID,
		Email:     s.email,
		From:      from,
		Title:     title,
		Letter:    &letterBody,
		Files:     nil,
		CreatedAt: time.Now().UTC(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.publisher.Publish(ctx, letter); err != nil {
		return fmt.Errorf("publish incoming letter: %w", err)
	}

	return nil
}

func (s *Session) Reset() {
	s.sender = ""
	s.email = ""
	s.userID = ""
	s.rcptSet = false
}

func (s *Session) Logout() error {
	return nil
}
