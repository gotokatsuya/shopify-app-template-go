package shopify

import (
	"context"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/domain"
)

// Client defines Shopify API interactions.
type Client interface {
	// ExchangeAccessToken trades an authorization code for an access token.
	ExchangeAccessToken(ctx context.Context, shop, code, apiKey, apiSecret, redirectURI string) (string, error)

	// GetProductsCount retrieves the product count for a shop.
	GetProductsCount(ctx context.Context, session *domain.Session) (int, error)

	// DoGraphQL executes a GraphQL query/mutation against the Admin API.
	DoGraphQL(ctx context.Context, session *domain.Session, query string, variables map[string]any, out any) error

	// EnsureWebhooks ensures that required webhooks are registered for the shop.
	EnsureWebhooks(ctx context.Context, session *domain.Session, webhookURL string) error

	// PingShop verifies the current access token by running a lightweight GraphQL query.
	PingShop(ctx context.Context, session *domain.Session) error

	// TODO: add generic REST/GraphQL helpers later.
}
