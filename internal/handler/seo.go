package handler

import (
	"fmt"
	"net/http"

	"github.com/resnia-dev/web/internal/content"
)

type SEO struct {
	posts  []content.Post
	domain string
}

func NewSEO(posts []content.Post, domain string) *SEO {
	return &SEO{posts: posts, domain: domain}
}

func (s *SEO) Robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "User-agent: *\nAllow: /\nSitemap: https://%s/sitemap.xml\n", s.domain)
}

func (s *SEO) Sitemap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml")
	fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprint(w, `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)

	pages := []string{"/", "/blog", "/changelog", "/forum", "/privacy", "/terms",
		"/conversations", "/calendar", "/automations", "/invoicing", "/crm", "/tickets", "/analytics", "/phone"}
	for _, p := range pages {
		fmt.Fprintf(w, "<url><loc>https://%s%s</loc></url>", s.domain, p)
	}

	for _, post := range content.Published(s.posts) {
		fmt.Fprintf(w, "<url><loc>https://%s/blog/%s</loc><lastmod>%s</lastmod></url>",
			s.domain, post.Slug, post.Date.Format("2006-01-02"))
	}

	fmt.Fprint(w, "</urlset>")
}
