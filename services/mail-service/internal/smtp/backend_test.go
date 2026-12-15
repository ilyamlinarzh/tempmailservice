package smtp

import (
	"context"
	"errors"
	"strings"
	"testing"

	gosmtp "github.com/emersion/go-smtp"

	"temp-mail/mail-service/internal/domain"
)

type recipientValidatorStub struct {
	userID string
	active bool
	err    error
	email  string
	calls  int
}

func (s *recipientValidatorStub) ValidateRecipient(_ context.Context, email string) (string, bool, error) {
	s.calls++
	s.email = email
	return s.userID, s.active, s.err
}

type letterPublisherStub struct {
	letter *domain.IncomingLetter
	err    error
	calls  int
}

func (s *letterPublisherStub) Publish(_ context.Context, letter *domain.IncomingLetter) error {
	s.calls++
	s.letter = letter
	return s.err
}

func newTestSession(validator *recipientValidatorStub, publisher *letterPublisherStub) *Session {
	backend := NewBackend(validator, publisher)
	session, err := backend.NewSession(nil)
	if err != nil {
		panic(err)
	}
	return session.(*Session)
}

func TestSessionRcptAcceptsActiveRecipientAndNormalizesAddress(t *testing.T) {
	validator := &recipientValidatorStub{userID: "user-123", active: true}
	session := newTestSession(validator, &letterPublisherStub{})

	err := session.Rcpt(" Test.User@Example.COM ", &gosmtp.RcptOptions{})
	if err != nil {
		t.Fatalf("Rcpt() error = %v", err)
	}
	if validator.email != "test.user@example.com" {
		t.Fatalf("validated email = %q, want normalized address", validator.email)
	}
	if session.email != "test.user@example.com" || session.userID != "user-123" || !session.rcptSet {
		t.Fatalf("session recipient state was not saved: %#v", session)
	}
}

func TestSessionRcptRejectsInvalidOrInactiveRecipient(t *testing.T) {
	tests := []struct {
		name      string
		address   string
		validator *recipientValidatorStub
	}{
		{name: "invalid address", address: "not-an-email", validator: &recipientValidatorStub{active: true}},
		{name: "inactive mailbox", address: "a@example.com", validator: &recipientValidatorStub{active: false}},
		{name: "validator failure", address: "a@example.com", validator: &recipientValidatorStub{err: errors.New("grpc unavailable")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := newTestSession(tt.validator, &letterPublisherStub{})
			if err := session.Rcpt(tt.address, &gosmtp.RcptOptions{}); err == nil {
				t.Fatal("Rcpt() error = nil, want rejection")
			}
			if session.rcptSet {
				t.Fatal("recipient state must remain unset after rejection")
			}
		})
	}
}

func TestSessionRcptAllowsOnlyOneRecipient(t *testing.T) {
	validator := &recipientValidatorStub{userID: "user-1", active: true}
	session := newTestSession(validator, &letterPublisherStub{})
	if err := session.Rcpt("a@example.com", &gosmtp.RcptOptions{}); err != nil {
		t.Fatalf("first Rcpt() error = %v", err)
	}
	if err := session.Rcpt("b@example.com", &gosmtp.RcptOptions{}); err == nil {
		t.Fatal("second Rcpt() error = nil, want rejection")
	}
	if validator.calls != 1 {
		t.Fatalf("validator calls = %d, want 1", validator.calls)
	}
}

func TestSessionDataRequiresRecipient(t *testing.T) {
	publisher := &letterPublisherStub{}
	session := newTestSession(&recipientValidatorStub{}, publisher)
	if err := session.Data(strings.NewReader("Subject: hello\r\n\r\nbody")); err == nil {
		t.Fatal("Data() error = nil, want recipient validation error")
	}
	if publisher.calls != 0 {
		t.Fatalf("publish calls = %d, want 0", publisher.calls)
	}
}

func TestSessionDataParsesAndPublishesLetter(t *testing.T) {
	validator := &recipientValidatorStub{userID: "user-123", active: true}
	publisher := &letterPublisherStub{}
	session := newTestSession(validator, publisher)
	if err := session.Rcpt("inbox@example.com", &gosmtp.RcptOptions{}); err != nil {
		t.Fatalf("Rcpt() error = %v", err)
	}

	raw := "From: Sender Example <sender@example.org>\r\nSubject: =?UTF-8?Q?Hello_=E2=9C=93?=\r\n\r\nMessage body"
	if err := session.Data(strings.NewReader(raw)); err != nil {
		t.Fatalf("Data() error = %v", err)
	}
	if publisher.calls != 1 || publisher.letter == nil {
		t.Fatalf("publisher calls=%d letter=%#v", publisher.calls, publisher.letter)
	}
	letter := publisher.letter
	if letter.MessageID == "" || letter.UserID != "user-123" || letter.Email != "inbox@example.com" {
		t.Fatalf("unexpected letter identity fields: %#v", letter)
	}
	if letter.Title == nil || *letter.Title != "Hello ✓" {
		t.Fatalf("decoded subject = %v, want %q", letter.Title, "Hello ✓")
	}
	if letter.From == nil || !strings.Contains(*letter.From, "sender@example.org") {
		t.Fatalf("sender = %v, want sender@example.org", letter.From)
	}
	if letter.Letter == nil || *letter.Letter != "Message body" {
		t.Fatalf("body = %v, want Message body", letter.Letter)
	}
	if letter.Files != nil || letter.CreatedAt.IsZero() {
		t.Fatalf("unexpected files or timestamp: %#v", letter)
	}
}

func TestSessionDataRejectsMalformedMessage(t *testing.T) {
	validator := &recipientValidatorStub{userID: "user-1", active: true}
	publisher := &letterPublisherStub{}
	session := newTestSession(validator, publisher)
	if err := session.Rcpt("a@example.com", &gosmtp.RcptOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := session.Data(strings.NewReader("this is not an RFC 5322 message")); err == nil {
		t.Fatal("Data() error = nil, want parse error")
	}
	if publisher.calls != 0 {
		t.Fatalf("publish calls = %d, want 0", publisher.calls)
	}
}

func TestSessionDataReturnsPublisherError(t *testing.T) {
	publishErr := errors.New("kafka unavailable")
	validator := &recipientValidatorStub{userID: "user-1", active: true}
	publisher := &letterPublisherStub{err: publishErr}
	session := newTestSession(validator, publisher)
	if err := session.Rcpt("a@example.com", &gosmtp.RcptOptions{}); err != nil {
		t.Fatal(err)
	}
	err := session.Data(strings.NewReader("Subject: test\r\n\r\nbody"))
	if !errors.Is(err, publishErr) {
		t.Fatalf("Data() error = %v, want wrapped %v", err, publishErr)
	}
}

func TestSessionResetClearsTransactionState(t *testing.T) {
	session := newTestSession(&recipientValidatorStub{userID: "user-1", active: true}, &letterPublisherStub{})
	if err := session.Mail("sender@example.org", &gosmtp.MailOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := session.Rcpt("a@example.com", &gosmtp.RcptOptions{}); err != nil {
		t.Fatal(err)
	}
	session.Reset()
	if session.sender != "" || session.email != "" || session.userID != "" || session.rcptSet {
		t.Fatalf("Reset() left transaction state: %#v", session)
	}
}
