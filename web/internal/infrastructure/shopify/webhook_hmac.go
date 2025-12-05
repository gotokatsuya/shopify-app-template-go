package shopify

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

// VerifyWebhookHMAC validates the Shopify webhook HMAC header against the payload.
func VerifyWebhookHMAC(secret string, payload []byte, headerHMAC string) bool {
	if secret == "" || headerHMAC == "" {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expected := mac.Sum(nil)

	provided, err := base64.StdEncoding.DecodeString(headerHMAC)
	if err != nil {
		return false
	}

	return hmac.Equal(expected, provided)
}
