package handler

import (
	"html/template"
	"net/http"

	"github.com/resnia-dev/web/internal/content"
)

// Changelog serves the changelog listing page.
type Changelog struct {
	tmpl   *template.Template
	posts  []content.Post
	domain string
}

func NewChangelog(tmpl *template.Template, posts []content.Post, domain string) *Changelog {
	return &Changelog{tmpl: tmpl, posts: posts, domain: domain}
}

func (cl *Changelog) Index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	cl.tmpl.ExecuteTemplate(w, "changelog.html", map[string]interface{}{
		"Title":       "Changelog — Resnia",
		"Description": "What's new in Resnia. Product updates and release notes.",
		"Posts":       cl.posts,
		"Domain":      cl.domain,
	})
}
