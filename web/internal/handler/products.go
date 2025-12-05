package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/config"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/session"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/auth"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/products"
)

// ProductsCountHandler returns the count of products.
func ProductsCountHandler(productService *products.Service, authService *auth.Service, cfg *config.Config, store session.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, ok := SessionFromContext(r.Context())
		if !ok {
			http.Error(w, "session not found in context", http.StatusUnauthorized)
			return
		}
		count, err := productService.GetProductsCount(r.Context(), sess)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]int{"count": count})
	})
}

// ProductsCreateHandler creates sample products.
func ProductsCreateHandler(productService *products.Service, authService *auth.Service, cfg *config.Config, store session.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, ok := SessionFromContext(r.Context())
		if !ok {
			http.Error(w, "session not found in context", http.StatusUnauthorized)
			return
		}
		success, err := productService.CreateSampleProducts(r.Context(), sess)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "error": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": success, "error": nil})
	})
}
