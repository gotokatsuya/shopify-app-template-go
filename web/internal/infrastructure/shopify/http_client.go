package shopify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/config"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/domain"
)

const defaultAPIVersion = "2024-01" // TODO: make configurable.

var ErrUnauthorizedToken = errors.New("unauthorized token")

// HTTPClient implements Client using Shopify REST endpoints.
type HTTPClient struct {
	cfg    *config.Config
	client *http.Client
}

// NewHTTPClient creates a new HTTPClient with default timeouts.
func NewHTTPClient(cfg *config.Config) *HTTPClient {
	return &HTTPClient{
		cfg:    cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// ExchangeAccessToken trades an authorization code for an access token.
func (c *HTTPClient) ExchangeAccessToken(ctx context.Context, shop, code, apiKey, apiSecret, redirectURI string) (string, error) {
	if shop == "" || code == "" {
		return "", errors.New("missing shop or code")
	}

	u := url.URL{
		Scheme: "https",
		Host:   shop,
		Path:   "/admin/oauth/access_token",
	}

	payload := struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
		Code         string `json:"code"`
	}{
		ClientID:     apiKey,
		ClientSecret: apiSecret,
		Code:         code,
	}

	buf, err := json.Marshal(&payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(buf))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// TODO: read response body for more details.
		return "", fmt.Errorf("unexpected status from access_token endpoint: %s", resp.Status)
	}

	var body struct {
		AccessToken string `json:"access_token"`
		Scope       string `json:"scope"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}

	if body.AccessToken == "" {
		return "", errors.New("empty access_token in response")
	}

	return body.AccessToken, nil
}

// GetProductsCount retrieves the product count via REST.
func (c *HTTPClient) GetProductsCount(ctx context.Context, session *domain.Session) (int, error) {
	if session == nil {
		return 0, errors.New("nil session")
	}

	u := url.URL{
		Scheme: "https",
		Host:   session.Shop,
		Path:   "/admin/api/" + defaultAPIVersion + "/products/count.json",
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("X-Shopify-Access-Token", session.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// TODO: return more descriptive error (body, headers).
		return 0, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var body struct {
		Count int `json:"count"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return 0, err
	}

	return body.Count, nil
}

// DoGraphQL executes a GraphQL query/mutation against the Admin API.
func (c *HTTPClient) DoGraphQL(ctx context.Context, session *domain.Session, query string, variables map[string]any, out any) error {
	if session == nil {
		return errors.New("nil session")
	}
	if query == "" {
		return errors.New("empty query")
	}

	u := url.URL{
		Scheme: "https",
		Host:   session.Shop,
		Path:   "/admin/api/" + defaultAPIVersion + "/graphql.json",
	}

	payload := map[string]any{
		"query":     query,
		"variables": variables,
	}

	buf, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(buf))
	if err != nil {
		return err
	}

	req.Header.Set("X-Shopify-Access-Token", session.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusUnauthorized {
			return ErrUnauthorizedToken
		}
		return fmt.Errorf("graphql request failed: %s", resp.Status)
	}

	if out == nil {
		// Caller doesn't care about response body.
		return nil
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return err
	}

	return nil
}

// EnsureWebhooks ensures that required webhooks are registered for the shop.
func (c *HTTPClient) EnsureWebhooks(ctx context.Context, session *domain.Session, webhookURL string) error {
	if session == nil {
		return errors.New("nil session")
	}
	if webhookURL == "" {
		return errors.New("empty webhookURL")
	}

	const mutation = `
mutation webhookSubscriptionCreate($topic: WebhookSubscriptionTopic!, $webhookSubscription: WebhookSubscriptionInput!) {
  webhookSubscriptionCreate(topic: $topic, webhookSubscription: $webhookSubscription) {
    userErrors {
      field
      message
    }
    webhookSubscription {
      id
      topic
      endpoint {
        __typename
      }
    }
  }
}
`

	topics := []string{
		"APP_UNINSTALLED",
		"CUSTOMERS_DATA_REQUEST",
		"CUSTOMERS_REDACT",
		"SHOP_REDACT",
	}

	for _, topic := range topics {
		vars := map[string]any{
			"topic": topic,
			"webhookSubscription": map[string]any{
				"callbackUrl": webhookURL,
				"format":      "JSON",
			},
		}

		var resp struct {
			Data struct {
				WebhookSubscriptionCreate struct {
					UserErrors []struct {
						Field   []string `json:"field"`
						Message string   `json:"message"`
					} `json:"userErrors"`
					WebhookSubscription struct {
						ID    string `json:"id"`
						Topic string `json:"topic"`
					} `json:"webhookSubscription"`
				} `json:"webhookSubscriptionCreate"`
			} `json:"data"`
		}

		if err := c.DoGraphQL(ctx, session, mutation, vars, &resp); err != nil {
			return err
		}

		if len(resp.Data.WebhookSubscriptionCreate.UserErrors) > 0 {
			ue := resp.Data.WebhookSubscriptionCreate.UserErrors[0]
			return fmt.Errorf("webhookSubscriptionCreate error for topic %s: %s", topic, ue.Message)
		}
	}

	return nil
}

// PingShop verifies the current access token by running a lightweight GraphQL query.
func (c *HTTPClient) PingShop(ctx context.Context, session *domain.Session) error {
	if session == nil {
		return errors.New("nil session")
	}

	const pingQuery = `
	{
	  shop {
	    id
	  }
	}`

	var resp map[string]any
	if err := c.DoGraphQL(ctx, session, pingQuery, nil, &resp); err != nil {
		return err
	}
	return nil
}

// Ensure HTTPClient implements Client.
var _ Client = (*HTTPClient)(nil)
