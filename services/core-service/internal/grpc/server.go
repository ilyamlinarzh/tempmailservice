package grpc

import (
	"net"

	"google.golang.org/grpc"

	mailboxv1 "temp-mail/shared/mailbox/v1"
)

func NewServer(mailboxServer *MailboxServer, authInterceptor grpc.UnaryServerInterceptor) *grpc.Server {
	server := grpc.NewServer(grpc.UnaryInterceptor(authInterceptor))

	mailboxv1.RegisterMailboxServiceServer(server, mailboxServer)
	mailboxv1.RegisterPublicServiceServer(server, mailboxServer)

	return server
}

func Serve(server *grpc.Server, listener net.Listener) error {
	return server.Serve(listener)
}
