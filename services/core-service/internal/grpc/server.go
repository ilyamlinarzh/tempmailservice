package grpc

import (
	"fmt"
	"net"

	"google.golang.org/grpc"

	mailboxv1 "temp-mail/shared/mailbox/v1"
)

func NewServer(mailboxServer *MailboxServer) *grpc.Server {
	server := grpc.NewServer()

	mailboxv1.RegisterMailboxServiceServer(
		server,
		mailboxServer,
	)

	return server
}

func Run(server *grpc.Server, address string) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}

	return server.Serve(listener)
}
