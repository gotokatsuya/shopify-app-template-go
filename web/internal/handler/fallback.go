package handler

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/config"
)

// AppShellHandler serves the app shell or redirects to the embedded app URL.
func AppShellHandler(cfg *config.Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only handle non-API routes here.
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}

		// Production: serve built index.html.
		indexPath := filepath.Join("frontend", "dist", "index.html")
		if cfg.IsEnvDev() {
			indexPath = filepath.Join("frontend", "index.html")
		}
		data, err := os.ReadFile(indexPath)
		if err != nil {
			http.Error(w, "failed to load app shell", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(data)
	})
}
