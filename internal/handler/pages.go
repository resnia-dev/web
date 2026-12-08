package handler

import (
	"html/template"
	"net/http"
)

// Pages serves static pages (landing, privacy, terms) using embedded templates.
type Pages struct {
	tmpl   *template.Template
	domain string
}

func NewPages(tmpl *template.Template, domain string) *Pages {
	return &Pages{tmpl: tmpl, domain: domain}
}

func (p *Pages) Landing(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	p.render(w, "landing.html", map[string]interface{}{
		"Title":       "Resnia — Shared inbox for teams",
		"Description": "Email, WhatsApp, and more in one place. The only shared inbox where even we can't read your messages.",
		"Domain":      p.domain,
	})
}

func (p *Pages) Privacy(w http.ResponseWriter, r *http.Request) {
	p.render(w, "privacy.html", map[string]interface{}{
		"Title":       "Privacy Policy — Resnia",
		"Description": "How Resnia handles your data.",
		"Domain":      p.domain,
	})
}

func (p *Pages) Terms(w http.ResponseWriter, r *http.Request) {
	p.render(w, "terms.html", map[string]interface{}{
		"Title":       "Terms of Service — Resnia",
		"Description": "Terms and conditions for using Resnia.",
		"Domain":      p.domain,
	})
}

func (p *Pages) render(w http.ResponseWriter, name string, data interface{}) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := p.tmpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "internal error", 500)
	}
}
