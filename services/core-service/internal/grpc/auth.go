package grpc

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"temp-mail/core-service/internal/services"
)

const (
	createWorkspaceMethod   = "/mailbox.v1.MailboxService/CreateWorkspace"
	validateRecipientMethod = "/mailbox.v1.MailboxService/ValidateRecipient"
)

func AuthInterceptor(users *services.UserService) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if info.FullMethod == createWorkspaceMethod || info.FullMethod == validateRecipientMethod {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "authorization required")
		}
		values := md.Get("authorization")
		if len(values) == 0 {
			return nil, status.Error(codes.Unauthenticated, "authorization required")
		}

		parts := strings.SplitN(values[0], " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization header")
		}

		user, err := users.GetByToken(ctx, strings.TrimSpace(parts[1]))
		if err != nil {
			return nil, status.Error(codes.Internal, "failed to authorize workspace")
		}
		if user == nil {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		ctx = context.WithValue(ctx, userContextKey{}, user.ID)
		return handler(ctx, req)
	}
}

func (s *MailboxServer) AuthInterceptor() grpc.UnaryServerInterceptor {
	return AuthInterceptor(s.users)
}
