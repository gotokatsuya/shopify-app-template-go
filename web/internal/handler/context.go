package handler

import (
	"context"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/domain"
)

type sessionKey struct{}

// WithSession stores the session in context.
func WithSession(ctx context.Context, s *domain.Session) context.Context {
	return context.WithValue(ctx, sessionKey{}, s)
}

// SessionFromContext retrieves the session from context.
func SessionFromContext(ctx context.Context) (*domain.Session, bool) {
	s, ok := ctx.Value(sessionKey{}).(*domain.Session)
	return s, ok
}
