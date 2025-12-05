package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/config"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/domain"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/session"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/shopify"
)

var ErrSessionUnauthorized = errors.New("session unauthorized")

// Service handles authentication and session-related flows.
type Service struct {
	cfg           *config.Config
	shopifyClient shopify.Client
	sessionStore  session.Store
}

// NewService constructs a new auth Service.
func NewService(cfg *config.Config, client shopify.Client, store session.Store) *Service {
	return &Service{
		cfg:           cfg,
		shopifyClient: client,
		sessionStore:  store,
	}
}

// generateState creates a random URL-safe state parameter.
func (s *Service) generateState() (string, error) {
	const length = 16
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// StartOAuth kicks off the OAuth flow by generating a redirect URL.
func (s *Service) StartOAuth(ctx context.Context, shop string, isOnline bool) (string, string, error) {
	_ = ctx
	_ = isOnline // TODO: honor online/offline access mode.

	if !strings.HasSuffix(strings.ToLower(shop), ".myshopify.com") {
		return "", "", errors.New("invalid shop domain")
	}

	state, err := s.generateState()
	if err != nil {
		return "", "", err
	}

	redirectURI := strings.TrimSuffix(s.cfg.AppURL, "/") + "/api/auth/callback"

	values := url.Values{}
	values.Set("client_id", s.cfg.ShopifyAPIKey)
	values.Set("scope", strings.Join(s.cfg.ShopifyScopes, ","))
	values.Set("redirect_uri", redirectURI)
	values.Set("state", state)
	// TODO: add grant_options[] for online tokens if needed.

	redirectURL := "https://" + shop + "/admin/oauth/authorize?" + values.Encode()
	return redirectURL, state, nil
}

// HandleCallback processes the OAuth callback and establishes a session.
func (s *Service) HandleCallback(ctx context.Context, r *http.Request) (string, string, error) {
	query := r.URL.Query()
	shop := query.Get("shop")
	code := query.Get("code")
	state := query.Get("state")
	hmacParam := query.Get("hmac")
	tsStr := query.Get("timestamp")

	if shop == "" || code == "" || state == "" || hmacParam == "" || tsStr == "" {
		return "", "", errors.New("missing required oauth parameters")
	}

	tsInt, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return "", "", errors.New("invalid timestamp")
	}
	timestamp := time.Unix(tsInt, 0)
	if time.Since(timestamp) > 5*time.Minute {
		return "", "", errors.New("oauth callback too old")
	}

	if !s.verifyHMAC(r) {
		return "", "", errors.New("invalid hmac")
	}

	redirectURI := strings.TrimSuffix(s.cfg.AppURL, "/") + "/api/auth/callback"
	accessToken, err := s.shopifyClient.ExchangeAccessToken(ctx, shop, code, s.cfg.ShopifyAPIKey, s.cfg.ShopifyAPISecret, redirectURI)
	if err != nil {
		return "", "", err
	}

	// TODO: generate a more robust session ID.
	sessionID, err := s.generateState()
	if err != nil {
		return "", "", err
	}

	sess := &domain.Session{
		ID:          sessionID,
		Shop:        shop,
		AccessToken: accessToken,
		IsOnline:    false,
		Scope:       strings.Join(s.cfg.ShopifyScopes, ","),
		ExpiresAt:   time.Time{},
	}

	if err := s.sessionStore.Save(ctx, sess); err != nil {
		return "", "", err
	}

	// Register webhooks for this shop.
	webhookURL := strings.TrimSuffix(s.cfg.AppURL, "/") + "/api/webhooks"
	if err := s.shopifyClient.EnsureWebhooks(ctx, sess, webhookURL); err != nil {
		return "", "", fmt.Errorf("failed to ensure webhooks: %w", err)
	}

	return "/", sessionID, nil
}

// ValidateSession checks if the session's access token is still valid.
func (s *Service) ValidateSession(ctx context.Context, sess *domain.Session) error {
	if sess == nil {
		return errors.New("nil session")
	}
	if err := s.shopifyClient.PingShop(ctx, sess); err != nil {
		if errors.Is(err, shopify.ErrUnauthorizedToken) {
			return ErrSessionUnauthorized
		}
		return err
	}
	return nil
}

// verifyHMAC validates the HMAC parameter on the OAuth callback.
func (s *Service) verifyHMAC(r *http.Request) bool {
	query := r.URL.Query()
	hmacParam := query.Get("hmac")
	if hmacParam == "" {
		return false
	}

	sorted := url.Values{}
	for key, values := range query {
		if key == "hmac" || key == "signature" {
			continue
		}
		for _, v := range values {
			sorted.Add(key, v)
		}
	}

	encoded := sorted.Encode()
	mac := hmac.New(sha256.New, []byte(s.cfg.ShopifyAPISecret))
	_, _ = mac.Write([]byte(encoded))
	expected := mac.Sum(nil)

	provided, err := hex.DecodeString(hmacParam)
	if err != nil {
		return false
	}

	return hmac.Equal(expected, provided)
}
