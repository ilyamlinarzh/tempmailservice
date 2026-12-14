package grpc

import (
	"context"

	"github.com/google/uuid"

	"temp-mail/core-service/internal/storage/redis"
	mailboxv1 "temp-mail/shared/mailbox/v1"
)

type MailboxServer struct {
	mailboxv1.UnimplementedMailboxServiceServer
	mailboxes *redis.MailboxStorage
}

func NewMailboxServer(
	mailboxes *redis.MailboxStorage,
) *MailboxServer {
	return &MailboxServer{
		mailboxes: mailboxes,
	}
}

func (s *MailboxServer) ValidateRecipient(
	ctx context.Context,
	req *mailboxv1.ValidateRecipientRequest,
) (*mailboxv1.ValidateRecipientResponse, error) {
	userID, err := s.mailboxes.GetUserID(ctx, req.GetEmail())
	if err != nil {
		return nil, err
	}

	if userID == "" {
		return &mailboxv1.ValidateRecipientResponse{
			Active: false,
		}, nil
	}

	if _, err := uuid.Parse(userID); err != nil {
		return nil, err
	}

	return &mailboxv1.ValidateRecipientResponse{
		Active: true,
		UserId: userID,
	}, nil
}
