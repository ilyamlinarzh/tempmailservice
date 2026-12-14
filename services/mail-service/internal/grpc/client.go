package grpc

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	mailboxv1 "temp-mail/shared/mailbox/v1"
)

type MailboxClient struct {
	conn   *grpc.ClientConn
	client mailboxv1.MailboxServiceClient
}

func NewMailboxClient(address string) (*MailboxClient, error) {
	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("create mailbox grpc client: %w", err)
	}

	return &MailboxClient{
		conn:   conn,
		client: mailboxv1.NewMailboxServiceClient(conn),
	}, nil
}

func (c *MailboxClient) ValidateRecipient(
	ctx context.Context,
	email string,
) (string, bool, error) {
	response, err := c.client.ValidateRecipient(
		ctx,
		&mailboxv1.ValidateRecipientRequest{
			Email: email,
		},
	)
	if err != nil {
		return "", false, fmt.Errorf("validate recipient: %w", err)
	}

	if !response.GetActive() {
		return "", false, nil
	}

	return response.GetUserId(), true, nil
}

func (c *MailboxClient) Close() error {
	return c.conn.Close()
}
