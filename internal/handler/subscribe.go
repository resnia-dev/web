package handler

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"github.com/resnia-dev/web/internal/repository"
)

var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type Subscribe struct {
	store *repository.SubscriberStore
}

func NewSubscribe(store *repository.SubscriberStore) *Subscribe {
	return &Subscribe{store: store}
}

func (h *Subscribe) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email   string `json:"email"`
		Website string `json:"website"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid JSON", 400)
		return
	}

	if req.Website != "" {
		jsonOK(w, map[string]string{"status": "ok"})
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if !emailRe.MatchString(req.Email) {
		jsonError(w, "invalid email", 400)
		return
	}

	if err := h.store.Add(req.Email); err != nil {
		jsonError(w, "failed to subscribe", 500)
		return
	}

	w.WriteHeader(201)
	jsonOK(w, map[string]string{"status": "ok"})
}

func (h *Subscribe) Unsubscribe(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")
	if email == "" {
		jsonError(w, "missing email", 400)
		return
	}

	if err := h.store.Remove(email); err != nil {
		jsonError(w, "failed to unsubscribe", 500)
		return
	}
	jsonOK(w, map[string]string{"status": "removed"})
}
