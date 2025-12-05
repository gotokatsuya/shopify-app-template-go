package domain

import "time"

// Session represents a Shopify session.
type Session struct {
	ID          string    // session ID
	Shop        string    // shop domain
	AccessToken string    // access token
	IsOnline    bool      // online/offline session flag
	Scope       string    // granted scopes
	ExpiresAt   time.Time // zero value if no expiry
}
