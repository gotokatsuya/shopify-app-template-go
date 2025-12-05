package shopify

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
)

// ExtractShopFromSessionToken verifies and extracts the shop domain from a Shopify session token (JWT).
func ExtractShopFromSessionToken(token string, apiSecret string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", errors.New("invalid token format")
	}

	sigInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(apiSecret))
	mac.Write([]byte(sigInput))
	expectedSig := mac.Sum(nil)

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return "", err
	}
	if !hmac.Equal(expectedSig, sig) {
		return "", errors.New("invalid token signature")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}

	var payload struct {
		Dest string `json:"dest"`
	}
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return "", err
	}
	if payload.Dest == "" {
		return "", errors.New("missing dest in token")
	}

	u, err := url.Parse(payload.Dest)
	if err != nil {
		return "", err
	}
	host := strings.ToLower(u.Host)
	if !strings.HasSuffix(host, ".myshopify.com") {
		return "", errors.New("invalid shop domain in session token")
	}
	return host, nil
}
