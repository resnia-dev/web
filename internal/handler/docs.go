package handler

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/resnia-dev/web/internal/content"
)

type Docs struct {
	index   *template.Template
	page    *template.Template
	posts   []content.Post
	errPage *ErrorPage
	domain  string
}

func NewDocs(index, page *template.Template, posts []content.Post, errPage *ErrorPage, domain string) *Docs {
	return &Docs{index: index, page: page, posts: content.ByOrder(posts), errPage: errPage, domain: domain}
}

func (d *Docs) Index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	d.index.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       "Docs — Resnia",
		"Description": "Documentación de la API y guías de integración de Resnia.",
		"Posts":       d.posts,
		"Domain":      d.domain,
		"Path":        "/docs",
	})
}

func (d *Docs) Page(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/docs/")
	if slug == "" {
		d.Index(w, r)
		return
	}

	idx := -1
	for i := range d.posts {
		if d.posts[i].Slug == slug {
			idx = i
			break
		}
	}
	if idx < 0 {
		d.errPage.Serve(w, r, 404)
		return
	}

	p := d.posts[idx]
	data := map[string]interface{}{
		"Title":       p.Title + " — Resnia Docs",
		"Description": p.Description,
		"Post":        &p,
		"Posts":       d.posts,
		"Domain":      d.domain,
		"Path":        "/docs/" + p.Slug,
	}
	if idx > 0 {
		data["Prev"] = &d.posts[idx-1]
	}
	if idx < len(d.posts)-1 {
		data["Next"] = &d.posts[idx+1]
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	d.page.ExecuteTemplate(w, "base", data)
}
