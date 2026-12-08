package handler

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/resnia-dev/web/internal/content"
)

type Blog struct {
	index  *template.Template
	post   *template.Template
	posts  []content.Post
	domain string
}

func NewBlog(index, post *template.Template, posts []content.Post, domain string) *Blog {
	return &Blog{index: index, post: post, posts: posts, domain: domain}
}

func (b *Blog) Index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	b.index.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       "Blog — Resnia",
		"Description": "Product updates, engineering and company news.",
		"Posts":       content.Published(b.posts),
		"Domain":      b.domain,
	})
}

func (b *Blog) Post(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/blog/")
	if slug == "" {
		b.Index(w, r)
		return
	}
	p := content.BySlug(content.Published(b.posts), slug)
	if p == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	b.post.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       p.Title + " — Resnia",
		"Description": p.Description,
		"Post":        p,
		"Domain":      b.domain,
	})
}
