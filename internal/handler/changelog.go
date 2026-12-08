package handler

import (
	"html/template"
	"net/http"

	"github.com/resnia-dev/web/internal/content"
)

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
	cl.tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       "Changelog — Resnia",
		"Description": "Actualizaciones de producto y notas de versión.",
		"Posts":       content.Published(cl.posts),
		"Domain":      cl.domain,
		"Path":        "/changelog",
	})
}
