package httpapi

import (
	"embed"
	"net/http"
)

// Swagger UI empaquetado en el binario (versión en swaggerui/VERSION): sin
// CDN de terceros y con una CSP que solo permite archivos propios.
//
//go:embed swaggerui/swagger-ui-bundle.js swaggerui/swagger-ui.css
var swaggerFiles embed.FS

const docsPage = `<!doctype html>
<html lang="es"><head><meta charset="utf-8"><title>Clutch API</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<link rel="stylesheet" href="/docs/swagger-ui.css"></head>
<body><div id="ui"></div><script src="/docs/swagger-ui-bundle.js"></script>
<script src="/docs/init.js"></script></body></html>`

const docsInit = `window.ui = SwaggerUIBundle({ url: "/openapi.yaml", dom_id: "#ui", deepLinking: true });`

func docsCSP(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy",
		"default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'")
	w.Header().Set("Cache-Control", "public, max-age=3600")
}

func (s *server) docs(w http.ResponseWriter, _ *http.Request) {
	docsCSP(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(docsPage))
}

func (s *server) docsAsset(w http.ResponseWriter, r *http.Request) {
	docsCSP(w)
	switch r.PathValue("file") {
	case "init.js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write([]byte(docsInit))
	case "swagger-ui-bundle.js":
		http.ServeFileFS(w, r, swaggerFiles, "swaggerui/swagger-ui-bundle.js")
	case "swagger-ui.css":
		http.ServeFileFS(w, r, swaggerFiles, "swaggerui/swagger-ui.css")
	default:
		writeProblem(w, r, http.StatusNotFound, "No encontrado", "")
	}
}

func (s *server) openapi(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write(s.spec)
}
