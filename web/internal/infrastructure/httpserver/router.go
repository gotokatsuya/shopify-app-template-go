package httpserver

import (
	"net/http"
	"path"
	"path/filepath"
	"strings"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/config"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/handler"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/session"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/auth"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/billing"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/products"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/webhook"
)

// Dependencies bundles the services required by the HTTP router.
type Dependencies struct {
	Config            *config.Config
	AuthService       *auth.Service
	BillingService    *billing.Service
	ProductService    *products.Service
	WebhookDispatcher *webhook.Dispatcher
	SessionStore      *session.MemoryStore
}

// NewRouter wires HTTP routes to their handlers.
func NewRouter(deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	// Static assets from frontend build.
	distDir := filepath.Join("frontend", "dist")
	if deps.Config.IsEnvDev() {
		distDir = filepath.Join("frontend")
	}
	staticFS := http.Dir(distDir)
	staticServer := http.FileServer(staticFS)
	if !deps.Config.IsEnvDev() {
		mux.Handle("/assets/", staticServer)
	}

	// TODO: add middleware like RequireInstalledShop/RequireActiveSession where appropriate.
	mux.Handle("/api/auth", handler.AuthHandler(deps.AuthService, deps.Config, deps.SessionStore))
	mux.Handle("/api/auth/callback", handler.AuthCallbackHandler(deps.AuthService, deps.Config, deps.SessionStore))

	protectedCount := RequireActiveSession(deps.SessionStore, deps.AuthService, deps.BillingService, deps.Config, handler.ProductsCountHandler(deps.ProductService, deps.AuthService, deps.Config, deps.SessionStore))
	protectedCreate := RequireActiveSession(deps.SessionStore, deps.AuthService, deps.BillingService, deps.Config, handler.ProductsCreateHandler(deps.ProductService, deps.AuthService, deps.Config, deps.SessionStore))
	mux.Handle("/api/products/count", protectedCount)
	mux.Handle("/api/products", protectedCreate)
	mux.Handle("/api/webhooks", handler.WebhooksHandler(deps.WebhookDispatcher, deps.Config))

	// Catch-all to serve static files or app shell.
	appShell := handler.AppShellHandler(deps.Config)
	installedAppShell := RequireInstalledShop(deps.SessionStore, appShell)
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Serve built static files if they exist.
		if serveBuiltStatic(staticFS, staticServer, w, r) {
			return
		}
		installedAppShell.ServeHTTP(w, r)
	}))

	return mux
}

// serveBuiltStatic attempts to serve a static file from the built frontend.
func serveBuiltStatic(fs http.FileSystem, fileServer http.Handler, w http.ResponseWriter, r *http.Request) bool {
	cleanPath := path.Clean(r.URL.Path)
	if cleanPath == "/" || strings.HasPrefix(cleanPath, "/api/") {
		return false
	}

	f, err := fs.Open(strings.TrimPrefix(cleanPath, "/"))
	if err != nil {
		return false
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil || stat.IsDir() {
		return false
	}

	fileServer.ServeHTTP(w, r)
	return true
}
