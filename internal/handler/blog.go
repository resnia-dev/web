package handler

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/resnia-dev/web/internal/content"
)

// Blog serves the blog listing and individual posts.
type Blog struct {
	tmpl   *template.Template
	posts  []content.Post
	domain string
}

func NewBlog(tmpl *template.Template, posts []content.Post, domain string) *Blog {
	return &Blog{tmpl: tmpl, posts: posts, domain: domain}
}

// Index renders the blog listing page with all published posts.
func (b *Blog) Index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	b.tmpl.ExecuteTemplate(w, "blog-index.html", map[string]interface{}{
		"Title":       "Blog — Resnia",
		"Description": "Product updates, engineering insights, and company news.",
		"Posts":       b.posts,
		"Domain":      b.domain,
	})
}

// Post renders a single blog post by slug extracted from the URL path.
func (b *Blog) Post(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/blog/")
	if slug == "" {
		b.Index(w, r)
		return
	}

	post := content.BySlug(b.posts, slug)
	if post == nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	b.tmpl.ExecuteTemplate(w, "blog-post.html", map[string]interface{}{
		"Title":       post.Title + " — Resnia",
		"Description": post.Description,
		"Post":        post,
		"Domain":      b.domain,
	})
}
