package handler

import (
	"fmt"
	"html"
	"net/http"
	"time"

	"github.com/resnia-dev/web/internal/content"
)

type Feed struct {
	posts  []content.Post
	domain string
}

func NewFeed(posts []content.Post, domain string) *Feed {
	return &Feed{posts: posts, domain: domain}
}

func (f *Feed) RSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")

	fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprint(w, `<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">`)
	fmt.Fprint(w, `<channel>`)
	fmt.Fprintf(w, `<title>Resnia Blog</title>`)
	fmt.Fprintf(w, `<link>https://%s/blog</link>`, f.domain)
	fmt.Fprintf(w, `<description>Updates from the Resnia team</description>`)
	fmt.Fprintf(w, `<language>es</language>`)
	fmt.Fprintf(w, `<atom:link href="https://%s/feed.xml" rel="self" type="application/rss+xml"/>`, f.domain)

	posts := content.Published(f.posts)
	if len(posts) > 0 {
		fmt.Fprintf(w, `<lastBuildDate>%s</lastBuildDate>`, posts[0].Date.Format(time.RFC1123Z))
	}

	limit := 20
	if len(posts) < limit {
		limit = len(posts)
	}
	for _, p := range posts[:limit] {
		fmt.Fprint(w, `<item>`)
		fmt.Fprintf(w, `<title>%s</title>`, html.EscapeString(p.Title))
		fmt.Fprintf(w, `<link>https://%s/blog/%s</link>`, f.domain, p.Slug)
		fmt.Fprintf(w, `<guid isPermaLink="true">https://%s/blog/%s</guid>`, f.domain, p.Slug)
		fmt.Fprintf(w, `<pubDate>%s</pubDate>`, p.Date.Format(time.RFC1123Z))
		if p.Description != "" {
			fmt.Fprintf(w, `<description>%s</description>`, html.EscapeString(p.Description))
		}
		fmt.Fprint(w, `</item>`)
	}

	fmt.Fprint(w, `</channel></rss>`)
}
