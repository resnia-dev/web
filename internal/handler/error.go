package handler

import (
	"html/template"
	"net/http"
)

var errorMessages = map[int][2]string{
	400: {"Solicitud incorrecta", "El servidor no pudo procesar la solicitud."},
	401: {"No autorizado", "Necesitas autenticarte para acceder a este recurso."},
	403: {"Acceso denegado", "No tienes permiso para acceder a este recurso."},
	404: {"Pagina no encontrada", "La pagina que buscas no existe o ha sido movida."},
	405: {"Metodo no permitido", "Este metodo HTTP no esta soportado para esta ruta."},
	408: {"Tiempo de espera agotado", "La solicitud tardo demasiado en completarse."},
	429: {"Demasiadas solicitudes", "Has enviado demasiadas solicitudes. Espera un momento."},
	500: {"Error interno", "Algo salio mal en el servidor. Intentalo de nuevo."},
	502: {"Puerta de enlace incorrecta", "El servidor recibio una respuesta invalida."},
	503: {"Servicio no disponible", "El servicio esta temporalmente fuera de linea."},
	504: {"Tiempo de espera del servidor", "El servidor no respondio a tiempo."},
}

type ErrorPage struct {
	tmpl   *template.Template
	domain string
}

func NewErrorPage(tmpl *template.Template, domain string) *ErrorPage {
	return &ErrorPage{tmpl: tmpl, domain: domain}
}

func (e *ErrorPage) Serve(w http.ResponseWriter, r *http.Request, code int) {
	msg := errorMessages[code]
	if msg[0] == "" {
		msg = [2]string{"Error", "Se ha producido un error inesperado."}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	e.tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":       msg[0] + " — Resnia",
		"Description": msg[1],
		"Domain":      e.domain,
		"Path":        r.URL.Path,
		"Code":        code,
		"Message":     msg[0],
		"Detail":      msg[1],
	})
}
