package handler

import (
	"html/template"
	"net/http"
)

type Pages struct {
	landing  *template.Template
	privacy  *template.Template
	terms    *template.Template
	notFound *template.Template
	domain   string
}

func NewPages(landing, privacy, terms, notFound *template.Template, domain string) *Pages {
	return &Pages{landing: landing, privacy: privacy, terms: terms, notFound: notFound, domain: domain}
}

func (p *Pages) NotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(404)
	p.notFound.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       "404 — Resnia",
		"Description": "Pagina no encontrada.",
		"Domain":      p.domain,
	})
}

func (p *Pages) Landing(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		p.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	p.landing.ExecuteTemplate(w, "landing", map[string]interface{}{
		"Domain": p.domain,
	})
}

func (p *Pages) Privacy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	p.privacy.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       "Privacidad — Resnia",
		"Description": "Como Resnia trata tus datos personales.",
		"Domain":      p.domain,
	})
}

func (p *Pages) Terms(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	p.terms.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       "Terminos — Resnia",
		"Description": "Terminos y condiciones de uso de Resnia.",
		"Domain":      p.domain,
	})
}
