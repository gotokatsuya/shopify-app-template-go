package webhook

import (
	"context"
	"errors"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/session"
)

// Dispatcher routes incoming webhooks to handlers.
type Dispatcher struct {
	sessionStore session.Store
}

// NewDispatcher constructs a webhook Dispatcher.
func NewDispatcher(store session.Store) *Dispatcher {
	return &Dispatcher{sessionStore: store}
}

// HandleAppUninstalled handles app uninstalled webhook.
func (d *Dispatcher) HandleAppUninstalled(ctx context.Context, shop string) error {
	if shop == "" {
		return errors.New("missing shop")
	}
	return d.sessionStore.DeleteByShop(ctx, shop)
}

// HandlePrivacyWebhook handles mandatory privacy webhooks.
func (d *Dispatcher) HandlePrivacyWebhook(ctx context.Context, topic string, body []byte) error {
	// TODO: log or stub privacy webhooks.
	return nil
}
