package smtp

import (
	"time"

	gosmtp "github.com/emersion/go-smtp"
)

func NewServer(
	address string,
	domain string,
	backend *Backend,
) *gosmtp.Server {
	server := gosmtp.NewServer(backend)

	server.Addr = address
	server.Domain = domain
	server.MaxMessageBytes = 10 * 1024 * 1024
	server.MaxRecipients = 1
	server.ReadTimeout = 30 * time.Second
	server.WriteTimeout = 30 * time.Second

	return server
}
