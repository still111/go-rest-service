package swagger

import (
	"embed"
	"net/http"
)

//go:embed openapi.yaml index.html
var assets embed.FS

func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /swagger", redirectSwagger)
	mux.HandleFunc("GET /swagger/", serveUI)
	mux.HandleFunc("GET /swagger/openapi.yaml", serveSpec)
}

func redirectSwagger(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
}

func serveSpec(w http.ResponseWriter, r *http.Request) {
	b, err := assets.ReadFile("openapi.yaml")
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(b)
}

func serveUI(w http.ResponseWriter, r *http.Request) {
	b, err := assets.ReadFile("index.html")
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}
