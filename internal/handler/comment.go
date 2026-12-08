package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/resnia-dev/web/internal/repository"
)

type Comments struct {
	store *repository.CommentStore
	rates map[string]time.Time
	mu    sync.Mutex
}

func NewComments(store *repository.CommentStore) *Comments {
	return &Comments{store: store, rates: make(map[string]time.Time)}
}

func (h *Comments) List(w http.ResponseWriter, r *http.Request) {
	slug := r.URL.Query().Get("post")
	if slug == "" {
		jsonError(w, "missing post param", 400)
		return
	}
	comments, err := h.store.List(slug)
	if err != nil {
		jsonError(w, "internal error", 500)
		return
	}
	if comments == nil {
		comments = []repository.Comment{}
	}
	jsonOK(w, comments)
}

func (h *Comments) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PostSlug string `json:"post_slug"`
		Author   string `json:"author"`
		Email    string `json:"email"`
		Body     string `json:"body"`
		ParentID string `json:"parent_id"`
		Website  string `json:"website"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid JSON", 400)
		return
	}

	if req.Website != "" {
		jsonOK(w, map[string]string{"status": "pending"})
		return
	}

	req.Author = strings.TrimSpace(req.Author)
	req.Email = strings.TrimSpace(req.Email)
	req.Body = strings.TrimSpace(req.Body)
	req.PostSlug = strings.TrimSpace(req.PostSlug)

	if req.PostSlug == "" || req.Author == "" || req.Body == "" {
		jsonError(w, "author, body and post_slug are required", 400)
		return
	}
	if len(req.Body) > 4000 {
		jsonError(w, "body too long (max 4000 chars)", 400)
		return
	}

	ip := r.RemoteAddr
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		ip = strings.Split(fwd, ",")[0]
	}

	h.mu.Lock()
	now := time.Now()
	for k, v := range h.rates {
		if now.Sub(v) > 60*time.Second {
			delete(h.rates, k)
		}
	}
	last, exists := h.rates[ip]
	if exists && now.Sub(last) < 30*time.Second {
		h.mu.Unlock()
		jsonError(w, "too many comments, try again later", 429)
		return
	}
	h.rates[ip] = now
	h.mu.Unlock()

	id := make([]byte, 8)
	rand.Read(id)

	comment := repository.Comment{
		ID:        hex.EncodeToString(id),
		PostSlug:  req.PostSlug,
		Author:    req.Author,
		Email:     req.Email,
		Body:      req.Body,
		ParentID:  req.ParentID,
		CreatedAt: now.UTC(),
		Approved:  false,
	}

	if err := h.store.Add(comment); err != nil {
		jsonError(w, "failed to save comment", 500)
		return
	}

	w.WriteHeader(201)
	jsonOK(w, map[string]string{"status": "pending", "id": comment.ID})
}

func jsonOK(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func JSONMethodNotAllowed(w http.ResponseWriter) {
	jsonError(w, "method not allowed", 405)
}

func JSONNotFound(w http.ResponseWriter) {
	jsonError(w, "not found", 404)
}
