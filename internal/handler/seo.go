package handler

import (
	"fmt"
	"net/http"

	"github.com/resnia-dev/web/internal/content"
)

type SEO struct {
	blogPosts []content.Post
	docsPosts []content.Post
	domain    string
}

func NewSEO(blogPosts, docsPosts []content.Post, domain string) *SEO {
	return &SEO{blogPosts: blogPosts, docsPosts: docsPosts, domain: domain}
}

func (s *SEO) Robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "User-agent: *\nAllow: /\nSitemap: https://%s/sitemap.xml\n", s.domain)
}

func (s *SEO) Sitemap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml")
	fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprint(w, `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)

	pages := []string{"/", "/blog", "/changelog", "/forum", "/docs", "/privacy", "/terms",
		"/conversations", "/calendar", "/automations", "/invoicing", "/crm", "/tickets", "/analytics", "/phone"}
	for _, p := range pages {
		fmt.Fprintf(w, "<url><loc>https://%s%s</loc></url>", s.domain, p)
	}

	for _, post := range content.Published(s.blogPosts) {
		fmt.Fprintf(w, "<url><loc>https://%s/blog/%s</loc><lastmod>%s</lastmod></url>",
			s.domain, post.Slug, post.Date.Format("2006-01-02"))
	}

	for _, doc := range s.docsPosts {
		fmt.Fprintf(w, "<url><loc>https://%s/docs/%s</loc></url>", s.domain, doc.Slug)
	}

	fmt.Fprint(w, "</urlset>")
}
