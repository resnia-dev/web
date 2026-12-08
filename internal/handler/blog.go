package handler

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/resnia-dev/web/internal/content"
)

type Blog struct {
	index   *template.Template
	post    *template.Template
	posts   []content.Post
	errPage *ErrorPage
	domain  string
}

func NewBlog(index, post *template.Template, posts []content.Post, errPage *ErrorPage, domain string) *Blog {
	return &Blog{index: index, post: post, posts: posts, errPage: errPage, domain: domain}
}

func (b *Blog) Index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	b.index.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       "Blog — Resnia",
		"Description": "Actualizaciones de producto, ingeniería y novedades.",
		"Posts":       content.Published(b.posts),
		"Domain":      b.domain,
		"Path":        "/blog",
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
		b.errPage.Serve(w, r, 404)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	b.post.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       p.Title + " — Resnia",
		"Description": p.Description,
		"Post":        p,
		"Domain":      b.domain,
		"Path":        "/blog/" + p.Slug,
	})
}
