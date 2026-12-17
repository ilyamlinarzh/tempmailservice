package grpc

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"temp-mail/core-service/internal/domain"
	"temp-mail/core-service/internal/services"
	redisstorage "temp-mail/core-service/internal/storage/redis"
	mailboxv1 "temp-mail/shared/mailbox/v1"
)

type userContextKey struct{}

type MailboxServer struct {
	mailboxv1.UnimplementedMailboxServiceServer
	mailboxv1.UnimplementedPublicServiceServer
	users          *services.UserService
	letters        *services.LetterService
	mailboxes      *services.MailboxService
	mailboxStorage *redisstorage.MailboxStorage
	mailDomain     string
	mailboxTTL     time.Duration
}

func NewMailboxServer(users *services.UserService, letters *services.LetterService, mailboxes *services.MailboxService, mailboxStorage *redisstorage.MailboxStorage, mailDomain string, mailboxTTL time.Duration) *MailboxServer {
	return &MailboxServer{users: users, letters: letters, mailboxes: mailboxes, mailboxStorage: mailboxStorage, mailDomain: mailDomain, mailboxTTL: mailboxTTL}
}

func UserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	userID, ok := ctx.Value(userContextKey{}).(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return uuid.Nil, status.Error(codes.Unauthenticated, "unauthorized")
	}
	return userID, nil
}

func (s *MailboxServer) CreateWorkspace(ctx context.Context, _ *mailboxv1.CreateWorkspaceRequest) (*mailboxv1.CreateWorkspaceResponse, error) {
	result, err := s.users.CreateWorkspace(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to create workspace")
	}
	return &mailboxv1.CreateWorkspaceResponse{UserId: result.User.ID.String(), Token: result.Token}, nil
}

func (s *MailboxServer) CreateMailbox(ctx context.Context, _ *mailboxv1.CreateMailboxRequest) (*mailboxv1.CreateMailboxResponse, error) {
	userID, err := UserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	email, err := s.mailboxes.CreateAddress(ctx, userID, s.mailDomain, s.mailboxTTL)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to create mailbox")
	}
	return &mailboxv1.CreateMailboxResponse{Email: email}, nil
}

func (s *MailboxServer) ExtendMailbox(ctx context.Context, req *mailboxv1.ExtendMailboxRequest) (*mailboxv1.ExtendMailboxResponse, error) {
	userID, err := UserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.mailboxes.ExtendAddress(ctx, userID, req.GetEmail(), s.mailboxTTL); err != nil {
		if errors.Is(err, services.ErrMailboxNotFound) {
			return nil, status.Error(codes.NotFound, "mailbox not found")
		}
		return nil, status.Error(codes.Internal, "failed to extend mailbox")
	}
	return &mailboxv1.ExtendMailboxResponse{Email: req.GetEmail(), TtlSeconds: int64(s.mailboxTTL.Seconds())}, nil
}

func (s *MailboxServer) ListLetters(ctx context.Context, req *mailboxv1.ListLettersRequest) (*mailboxv1.ListLettersResponse, error) {
	userID, err := UserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	limit, offset := int(req.GetLimit()), int(req.GetOffset())
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 50 || offset < 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid limit or offset")
	}
	items, err := s.letters.ListByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get letters")
	}
	result := &mailboxv1.ListLettersResponse{Letters: make([]*mailboxv1.Letter, 0, len(items))}
	for i := range items {
		result.Letters = append(result.Letters, letterToProto(&items[i]))
	}
	return result, nil
}

func (s *MailboxServer) GetLetter(ctx context.Context, req *mailboxv1.GetLetterRequest) (*mailboxv1.Letter, error) {
	userID, err := UserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	letterID, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid letter id")
	}
	letter, err := s.letters.GetByID(ctx, userID, letterID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get letter")
	}
	if letter == nil {
		return nil, status.Error(codes.NotFound, "letter not found")
	}
	return letterToProto(letter), nil
}

func (s *MailboxServer) DeleteLetters(ctx context.Context, _ *mailboxv1.DeleteLettersRequest) (*mailboxv1.DeleteLettersResponse, error) {
	userID, err := UserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	count, err := s.letters.DeleteByUserID(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to delete letters")
	}
	return &mailboxv1.DeleteLettersResponse{DeletedCount: count}, nil
}

func (s *MailboxServer) ValidateRecipient(ctx context.Context, req *mailboxv1.ValidateRecipientRequest) (*mailboxv1.ValidateRecipientResponse, error) {
	userID, err := s.mailboxStorage.GetUserID(ctx, req.GetEmail())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to validate recipient")
	}
	if userID == "" {
		return &mailboxv1.ValidateRecipientResponse{Active: false}, nil
	}
	if _, err := uuid.Parse(userID); err != nil {
		return nil, status.Error(codes.Internal, "invalid mailbox owner")
	}
	return &mailboxv1.ValidateRecipientResponse{Active: true, UserId: userID}, nil
}

func letterToProto(letter *domain.Letter) *mailboxv1.Letter {
	result := &mailboxv1.Letter{Id: letter.ID.String(), MessageId: letter.MessageID.String(), UserId: letter.UserID.String(), Email: letter.Email, CreatedAt: timestamppb.New(letter.CreatedAt)}
	if letter.From != nil {
		result.From = letter.From
	}
	if letter.Title != nil {
		result.Title = letter.Title
	}
	if letter.Body != nil {
		result.Body = letter.Body
	}
	if letter.Files != nil {
		result.Files = letter.Files
	}
	return result
}
