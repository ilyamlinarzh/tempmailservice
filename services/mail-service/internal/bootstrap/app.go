package bootstrap

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"temp-mail/mail-service/internal/config"
)

func AppRun(cfg *config.Config) error {
	mailboxClient, err := InitMailboxClient(cfg)
	if err != nil {
		return fmt.Errorf("init mailbox client: %w", err)
	}
	defer mailboxClient.Close()

	producer := InitKafkaProducer(cfg)
	defer producer.Close()

	smtpServer := InitSMTPServer(cfg, mailboxClient, producer)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	go func() {
		if err := smtpServer.ListenAndServe(); err != nil {
			panic(fmt.Errorf("SMTP server: %w", err))
		}
	}()

	<-stop

	return smtpServer.Close()
}
