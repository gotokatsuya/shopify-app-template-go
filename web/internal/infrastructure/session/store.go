package session

import (
	"context"
	"errors"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/domain"
)

var ErrNotFound = errors.New("session not found")

// Store abstracts session persistence.
type Store interface {
	GetByID(ctx context.Context, id string) (*domain.Session, error)
	GetByShop(ctx context.Context, shop string) (*domain.Session, error)
	Save(ctx context.Context, s *domain.Session) error
	DeleteByID(ctx context.Context, id string) error
	DeleteByShop(ctx context.Context, shop string) error
}

// TODO: define concrete error values (e.g., ErrNotFound).
