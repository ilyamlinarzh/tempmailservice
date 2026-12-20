package bootstrap

import (
	"temp-mail/mail-service/internal/config"
	grpcclient "temp-mail/mail-service/internal/grpc"
	"temp-mail/mail-service/internal/kafka"
	smtpserver "temp-mail/mail-service/internal/smtp"

	gosmtp "github.com/emersion/go-smtp"
)

func InitMailboxClient(cfg *config.Config) (*grpcclient.MailboxClient, error) {
	return grpcclient.NewMailboxClient(cfg.CoreGRPCAddr)
}

func InitKafkaProducer(cfg *config.Config) *kafka.Producer {
	return kafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaTopic)
}

func InitSMTPServer(
	cfg *config.Config,
	mailboxClient *grpcclient.MailboxClient,
	producer *kafka.Producer,
) *gosmtp.Server {
	backend := smtpserver.NewBackend(mailboxClient, producer)

	return smtpserver.NewServer(
		cfg.SMTPAddr,
		cfg.MailDomain,
		backend,
	)
}
