package handler

import (
	"net/http"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/config"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/session"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/auth"
)

// AuthHandler starts the OAuth flow.
func AuthHandler(authService *auth.Service, cfg *config.Config, store session.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		shop := r.URL.Query().Get("shop")
		if shop == "" {
			http.Error(w, "missing shop", http.StatusBadRequest)
			return
		}

		// TODO: determine online vs offline mode.
		redirectURL, state, err := authService.StartOAuth(r.Context(), shop, false)
		if err != nil {
			http.Error(w, "failed to start oauth", http.StatusInternalServerError)
			return
		}

		// TODO: adjust cookie attributes (SameSite, MaxAge) as needed.
		http.SetCookie(w, &http.Cookie{
			Name:     "shopify_oauth_state",
			Value:    state,
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
		})

		if IsEmbeddedRequest(r) {
			WriteTopLevelRedirect(w, r, redirectURL)
			return
		}

		http.Redirect(w, r, redirectURL, http.StatusFound)
	})
}

// AuthCallbackHandler completes the OAuth callback.
func AuthCallbackHandler(authService *auth.Service, cfg *config.Config, store session.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stateCookie, err := r.Cookie("shopify_oauth_state")
		if err != nil {
			http.Error(w, "missing state cookie", http.StatusBadRequest)
			return
		}

		stateFromCookie := stateCookie.Value
		stateParam := r.URL.Query().Get("state")
		if stateParam == "" || stateParam != stateFromCookie {
			http.Error(w, "invalid state", http.StatusBadRequest)
			return
		}

		redirectURL, sessionID, err := authService.HandleCallback(r.Context(), r)
		if err != nil {
			// TODO: map specific errors to status codes.
			http.Error(w, "oauth callback error", http.StatusBadRequest)
			return
		}

		// Persist session ID cookie for later resolution.
		http.SetCookie(w, &http.Cookie{
			Name:     "shopify_session_id",
			Value:    sessionID,
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
		})

		// Clear state cookie.
		http.SetCookie(w, &http.Cookie{
			Name:     "shopify_oauth_state",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   true,
		})

		http.Redirect(w, r, redirectURL, http.StatusFound)
	})
}
