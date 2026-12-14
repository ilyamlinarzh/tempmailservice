package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"temp-mail/core-service/internal/services"
)

type Handler struct {
	users      *services.UserService
	letters    *services.LetterService
	mailboxes  *services.MailboxService
	mailDomain string
	mailboxTTL time.Duration
}

func NewHandler(
	users *services.UserService,
	letters *services.LetterService,
	mailboxes *services.MailboxService,
	mailDomain string,
	mailboxTTL time.Duration,
) *Handler {
	return &Handler{
		users:      users,
		letters:    letters,
		mailboxes:  mailboxes,
		mailDomain: mailDomain,
		mailboxTTL: mailboxTTL,
	}
}

func (h *Handler) CreateWorkspace(w http.ResponseWriter, r *http.Request) {
	result, err := h.users.CreateWorkspace(r.Context())
	if err != nil {
		http.Error(w, "failed to create workspace", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"user_id": result.User.ID.String(),
		"token":   result.Token,
	})
}

func (h *Handler) ListLetters(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	limit := 20
	offset := 0

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 50 {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		limit = parsed
	}

	if value := r.URL.Query().Get("offset"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			http.Error(w, "invalid offset", http.StatusBadRequest)
			return
		}
		offset = parsed
	}

	letters, err := h.letters.ListByUserID(
		r.Context(),
		user.ID,
		limit,
		offset,
	)
	if err != nil {
		http.Error(w, "failed to get letters", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, letters)
}

func (h *Handler) GetLetter(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	letterID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid letter id", http.StatusBadRequest)
		return
	}

	letter, err := h.letters.GetByID(r.Context(), user.ID, letterID)
	if err != nil {
		http.Error(w, "failed to get letter", http.StatusInternalServerError)
		return
	}

	if letter == nil {
		http.Error(w, "letter not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, letter)
}

func (h *Handler) CreateMailbox(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	email, err := h.mailboxes.CreateAddress(
		r.Context(),
		user.ID,
		h.mailDomain,
		h.mailboxTTL,
	)
	if err != nil {
		http.Error(w, "failed to create mailbox", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"email": email,
	})
}

func (h *Handler) ExtendMailbox(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	email := r.PathValue("email")

	err := h.mailboxes.ExtendAddress(
		r.Context(),
		user.ID,
		email,
		h.mailboxTTL,
	)
	if err != nil {
		if errors.Is(err, services.ErrMailboxNotFound) {
			http.Error(w, "mailbox not found", http.StatusNotFound)
			return
		}

		http.Error(w, "failed to extend mailbox", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"email":       email,
		"ttl_seconds": int64(h.mailboxTTL.Seconds()),
	})
}

func (h *Handler) DeleteLetters(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	deletedCount, err := h.letters.DeleteByUserID(
		r.Context(),
		user.ID,
	)
	if err != nil {
		http.Error(w, "failed to delete letters", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]int64{
		"deleted_count": deletedCount,
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		return
	}
}
