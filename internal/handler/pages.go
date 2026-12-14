package handler

import (
	"html/template"
	"net/http"
	"strings"
)

type Pages struct {
	landing *template.Template
	privacy *template.Template
	terms   *template.Template
	support *template.Template
	modules map[string]*template.Template
	errPage *ErrorPage
	domain  string
}

func NewPages(landing, privacy, terms, support *template.Template, modules map[string]*template.Template, errPage *ErrorPage, domain string) *Pages {
	return &Pages{landing: landing, privacy: privacy, terms: terms, support: support, modules: modules, errPage: errPage, domain: domain}
}

func (p *Pages) Landing(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		p.errPage.Serve(w, r, 404)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	p.landing.ExecuteTemplate(w, "landing", map[string]interface{}{
		"Domain": p.domain,
		"Path":   "/",
	})
}

func (p *Pages) Privacy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	p.privacy.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       "Privacidad — Resnia",
		"Description": "Como Resnia trata tus datos personales.",
		"Domain":      p.domain,
		"Path":        "/privacy",
	})
}

func (p *Pages) Terms(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	p.terms.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       "Terminos — Resnia",
		"Description": "Terminos y condiciones de uso de Resnia.",
		"Domain":      p.domain,
		"Path":        "/terms",
	})
}

func (p *Pages) Support(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	p.support.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       "Soporte — Resnia",
		"Description": "Contacta con el equipo de soporte de Resnia.",
		"Domain":      p.domain,
		"Path":        "/support",
	})
}

func (p *Pages) Module(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/")
	tmpl, ok := p.modules[slug]
	if !ok {
		p.errPage.Serve(w, r, 404)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.ExecuteTemplate(w, "demo-"+slug, map[string]interface{}{
		"Domain": p.domain,
		"Path":   "/" + slug,
	})
}
