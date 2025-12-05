package handler

import (
	"io"
	"net/http"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/config"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/shopify"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/usecase/webhook"
)

// WebhooksHandler handles webhook callbacks.
func WebhooksHandler(dispatcher *webhook.Dispatcher, cfg *config.Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		hmacHeader := r.Header.Get("X-Shopify-Hmac-Sha256")
		topic := r.Header.Get("X-Shopify-Topic")
		shop := r.Header.Get("X-Shopify-Shop-Domain")

		if !shopify.VerifyWebhookHMAC(cfg.ShopifyAPISecret, body, hmacHeader) {
			http.Error(w, "invalid webhook hmac", http.StatusUnauthorized)
			return
		}

		ctx := r.Context()

		switch topic {
		case "app/uninstalled":
			if err := dispatcher.HandleAppUninstalled(ctx, shop); err != nil {
				// TODO: log error.
			}
		case "customers/data_request", "customers/redact", "shop/redact":
			if err := dispatcher.HandlePrivacyWebhook(ctx, topic, body); err != nil {
				// TODO: log error.
			}
		default:
			// TODO: optionally log unhandled topic.
		}

		w.WriteHeader(http.StatusOK)
	})
}
