package httpserver

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/config"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/domain"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/handler"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/session"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/shopify"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/auth"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/billing"
)

var errInvalidShopDomain = errors.New("invalid shop domain")

// sanitizeShopDomain ensures the shop domain is a valid *.myshopify.com host.
func sanitizeShopDomain(shop string) (string, error) {
	shop = strings.TrimSpace(strings.ToLower(shop))
	if shop == "" {
		return "", nil
	}
	if !strings.HasSuffix(shop, ".myshopify.com") {
		return "", errInvalidShopDomain
	}
	return shop, nil
}

// RequireInstalledShop ensures the shop has installed the app.
func RequireInstalledShop(store session.Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Bypass ExitIframe routes.
		if strings.HasPrefix(strings.ToLower(r.URL.Path), "/exitiframe") {
			next.ServeHTTP(w, r)
			return
		}

		shop, err := sanitizeShopDomain(r.URL.Query().Get("shop"))
		if err != nil {
			http.Error(w, "invalid shop parameter", http.StatusBadRequest)
			return
		}
		if shop == "" {
			target := "/api/auth"
			if handler.IsXHRRequest(r) {
				handler.WriteReauthorizeHeaders(w, target)
				return
			}
			if handler.IsEmbeddedRequest(r) {
				handler.WriteTopLevelRedirect(w, r, target)
				return
			}
			http.Redirect(w, r, target, http.StatusFound)
			return
		}

		sess, err := store.GetByShop(r.Context(), shop)
		if err != nil || sess == nil || sess.AccessToken == "" {
			target := "/api/auth?shop=" + shop
			if handler.IsXHRRequest(r) {
				handler.WriteReauthorizeHeaders(w, target)
				return
			}
			if handler.IsEmbeddedRequest(r) {
				handler.WriteTopLevelRedirect(w, r, target)
				return
			}
			http.Redirect(w, r, target, http.StatusFound)
			return
		}

		ctx := handler.WithSession(r.Context(), sess)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireActiveSession ensures there is an active Shopify session for the request.
func RequireActiveSession(store session.Store, authService *auth.Service, billingService *billing.Service, cfg *config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var sess *domain.Session
		var shop string
		var err error

		// 1) query param
		if qs := r.URL.Query().Get("shop"); qs != "" {
			shop, err = sanitizeShopDomain(qs)
			if err != nil {
				http.Error(w, "invalid shop parameter", http.StatusBadRequest)
				return
			}
		}

		// 2) cookie session
		if c, errCookie := r.Cookie("shopify_session_id"); errCookie == nil && c.Value != "" {
			if s, errStore := store.GetByID(r.Context(), c.Value); errStore == nil && s != nil {
				sess = s
				if shop == "" {
					if sShop, serr := sanitizeShopDomain(sess.Shop); serr == nil {
						shop = sShop
					}
				}
			}
		}

		// 3) bearer token (only if session still nil)
		if sess == nil && shop == "" && cfg != nil {
			authz := r.Header.Get("Authorization")
			if strings.HasPrefix(authz, "Bearer ") {
				tokenShop, errToken := shopify.ExtractShopFromSessionToken(
					strings.TrimPrefix(authz, "Bearer "),
					cfg.ShopifyAPISecret,
				)
				if errToken == nil {
					if sShop, serr := sanitizeShopDomain(tokenShop); serr == nil {
						shop = sShop
					}
				}
			}
		}

		if shop == "" {
			target := "/api/auth"
			if handler.IsXHRRequest(r) {
				handler.WriteReauthorizeHeaders(w, target)
				return
			}
			if handler.IsEmbeddedRequest(r) {
				handler.WriteTopLevelRedirect(w, r, target)
				return
			}
			http.Redirect(w, r, target, http.StatusFound)
			return
		}

		if sess == nil {
			sess, err = store.GetByShop(r.Context(), shop)
			if err != nil || sess == nil || sess.AccessToken == "" {
				target := "/api/auth?shop=" + shop
				if handler.IsXHRRequest(r) {
					handler.WriteReauthorizeHeaders(w, target)
					return
				}
				if handler.IsEmbeddedRequest(r) {
					handler.WriteTopLevelRedirect(w, r, target)
					return
				}
				http.Redirect(w, r, target, http.StatusFound)
				return
			}
		}

		if sess.Shop != "" && shop != "" && !strings.EqualFold(sess.Shop, shop) {
			target := "/api/auth?shop=" + shop
			if handler.IsXHRRequest(r) {
				handler.WriteReauthorizeHeaders(w, target)
				return
			}
			if handler.IsEmbeddedRequest(r) {
				handler.WriteTopLevelRedirect(w, r, target)
				return
			}
			http.Redirect(w, r, target, http.StatusFound)
			return
		}

		if err := authService.ValidateSession(r.Context(), sess); err != nil {
			if err == auth.ErrSessionUnauthorized {
				target := "/api/auth?shop=" + shop
				if handler.IsXHRRequest(r) {
					handler.WriteReauthorizeHeaders(w, target)
					return
				}
				if handler.IsEmbeddedRequest(r) {
					handler.WriteTopLevelRedirect(w, r, target)
					return
				}
				http.Redirect(w, r, target, http.StatusFound)
				return
			}
			http.Error(w, "failed to validate session", http.StatusInternalServerError)
			return
		}

		if cfg != nil && cfg.BillingEnabled {
			needsRedirect, redirectURL, err := billingService.EnsureActiveBilling(r.Context(), sess)
			if err != nil {
				http.Error(w, "failed to ensure billing", http.StatusInternalServerError)
				return
			}
			if needsRedirect {
				if handler.IsXHRRequest(r) {
					handler.WriteReauthorizeHeaders(w, redirectURL)
					return
				}
				if handler.IsEmbeddedRequest(r) {
					handler.WriteTopLevelRedirect(w, r, redirectURL)
					return
				}
				http.Redirect(w, r, redirectURL, http.StatusFound)
				return
			}
		}

		ctx := handler.WithSession(r.Context(), sess)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// WithAccessControlHeaders adds CORS/access-control headers for embedded apps.
func WithAccessControlHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow embedding in Shopify admin.
		w.Header().Set("Content-Security-Policy", "frame-ancestors https://admin.shopify.com https://*.myshopify.com 'self'")

		// Basic CORS setup.
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Requested-With, X-Shopify-Access-Token, X-Shopify-Shop-Domain, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Expose-Headers", "X-Shopify-API-Request-Failure-Reauthorize-Url")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
