package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/resnia-dev/web/internal/repository"
)

type Forum struct {
	index   *template.Template
	thread  *template.Template
	store   *repository.ThreadStore
	errPage *ErrorPage
	domain  string
}

func NewForum(index, thread *template.Template, store *repository.ThreadStore, errPage *ErrorPage, domain string) *Forum {
	return &Forum{index: index, thread: thread, store: store, errPage: errPage, domain: domain}
}

func (h *Forum) Index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/forum" && r.URL.Path != "/forum/" {
		h.errPage.Serve(w, r, 404)
		return
	}

	threads, err := h.store.List()
	if err != nil {
		h.errPage.Serve(w, r, 500)
		return
	}

	type listThread struct {
		Slug       string
		Title      string
		Author     string
		CreatedAt  time.Time
		Upvotes    int
		Pinned     bool
		Locked     bool
		ReplyCount int
	}
	var list []listThread
	for _, t := range threads {
		count := 0
		for _, r := range t.Replies {
			if r.Approved {
				count++
			}
		}
		list = append(list, listThread{
			Slug:       t.Slug,
			Title:      t.Title,
			Author:     t.Author,
			CreatedAt:  t.CreatedAt,
			Upvotes:    t.Upvotes,
			Pinned:     t.Pinned,
			Locked:     t.Locked,
			ReplyCount: count,
		})
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	h.index.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       "Foro — Resnia",
		"Description": "Discusiones de la comunidad Resnia.",
		"Domain":      h.domain,
		"Path":        "/forum",
		"Threads":     list,
	})
}

func (h *Forum) Thread(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/forum/")
	slug = strings.TrimSuffix(slug, "/")
	if slug == "" {
		http.Redirect(w, r, "/forum", 301)
		return
	}

	thread, err := h.store.Get(slug)
	if err != nil {
		h.errPage.Serve(w, r, 500)
		return
	}
	if thread == nil {
		h.errPage.Serve(w, r, 404)
		return
	}

	var approved []repository.Reply
	for _, r := range thread.Replies {
		if r.Approved {
			approved = append(approved, r)
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	h.thread.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       thread.Title + " — Foro Resnia",
		"Description": thread.Title,
		"Domain":      h.domain,
		"Path":        "/forum/" + thread.Slug,
		"Thread":      thread,
		"Replies":     approved,
	})
}

func (h *Forum) CreateThread(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title   string `json:"title"`
		Author  string `json:"author"`
		Body    string `json:"body"`
		Website string `json:"website"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid JSON", 400)
		return
	}

	if req.Website != "" {
		jsonOK(w, map[string]string{"status": "pending"})
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Author = strings.TrimSpace(req.Author)
	req.Body = strings.TrimSpace(req.Body)

	if req.Title == "" || req.Author == "" || req.Body == "" {
		jsonError(w, "title, author, and body are required", 400)
		return
	}
	if len(req.Title) > 200 {
		jsonError(w, "title too long (max 200 chars)", 400)
		return
	}
	if len(req.Body) > 10000 {
		jsonError(w, "body too long (max 10000 chars)", 400)
		return
	}

	id := make([]byte, 8)
	rand.Read(id)

	slug := repository.Slugify(req.Title)
	if slug == "" {
		slug = hex.EncodeToString(id)
	}

	thread := repository.Thread{
		ID:        hex.EncodeToString(id),
		Slug:      slug + "-" + hex.EncodeToString(id[:4]),
		Title:     req.Title,
		Author:    req.Author,
		Body:      req.Body,
		CreatedAt: time.Now().UTC(),
		Approved:  false,
	}

	if err := h.store.Add(thread); err != nil {
		jsonError(w, "failed to save thread", 500)
		return
	}

	w.WriteHeader(201)
	jsonOK(w, map[string]string{"status": "pending", "id": thread.ID})
}

func (h *Forum) CreateReply(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/api/forum/")
	slug = strings.TrimSuffix(slug, "/replies")
	if slug == "" {
		jsonError(w, "missing thread slug", 400)
		return
	}

	var req struct {
		Author   string `json:"author"`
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
	req.Body = strings.TrimSpace(req.Body)

	if req.Author == "" || req.Body == "" {
		jsonError(w, "author and body are required", 400)
		return
	}
	if len(req.Body) > 4000 {
		jsonError(w, "body too long (max 4000 chars)", 400)
		return
	}

	id := make([]byte, 8)
	rand.Read(id)

	reply := repository.Reply{
		ID:        hex.EncodeToString(id),
		Author:    req.Author,
		Body:      req.Body,
		ParentID:  req.ParentID,
		CreatedAt: time.Now().UTC(),
		Approved:  false,
	}

	if err := h.store.AddReply(slug, reply); err != nil {
		jsonError(w, "failed to save reply", 500)
		return
	}

	w.WriteHeader(201)
	jsonOK(w, map[string]string{"status": "pending", "id": reply.ID})
}

func (h *Forum) VoteThread(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/api/forum/")
	slug = strings.TrimSuffix(slug, "/vote")
	if slug == "" {
		jsonError(w, "missing thread slug", 400)
		return
	}

	var req struct {
		Direction string `json:"direction"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid JSON", 400)
		return
	}

	delta := 1
	if req.Direction == "down" {
		delta = -1
	}

	if err := h.store.Vote(slug, delta); err != nil {
		jsonError(w, "failed to vote", 500)
		return
	}
	jsonOK(w, map[string]string{"status": "ok"})
}
