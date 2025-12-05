package shopify

import "github.com/gotokatsuya/shopify-app-template-go/web/internal/config"

// NewClient provides the default Shopify client implementation.
func NewClient(cfg *config.Config) Client {
	return NewHTTPClient(cfg)
}
