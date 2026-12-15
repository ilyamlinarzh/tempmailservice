package http

import (
	"net/http"
	"time"

	"temp-mail/core-service/internal/services"
)

func NewRouter(
	userService *services.UserService,
	letterService *services.LetterService,
	mailboxService *services.MailboxService,
	mailDomain string,
	mailboxTTL time.Duration,
) http.Handler {
	handler := NewHandler(
		userService,
		letterService,
		mailboxService,
		mailDomain,
		mailboxTTL,
	)

	mux := http.NewServeMux()
	auth := AuthMiddleware(userService)

	mux.HandleFunc("POST /api/v1/workspaces", handler.CreateWorkspace)
	mux.Handle("POST /api/v1/mailboxes", auth(http.HandlerFunc(handler.CreateMailbox)))
	mux.Handle("GET /api/v1/letters", auth(http.HandlerFunc(handler.ListLetters)))
	mux.Handle("GET /api/v1/letters/{id}", auth(http.HandlerFunc(handler.GetLetter)))

	mux.Handle(
		"POST /api/v1/mailboxes/{email}/extend",
		auth(http.HandlerFunc(handler.ExtendMailbox)),
	)

	mux.Handle(
		"DELETE /api/v1/letters",
		auth(http.HandlerFunc(handler.DeleteLetters)),
	)

	return CORS()(mux)
}
