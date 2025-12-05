package products

import (
	"context"
	"errors"
	"fmt"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/domain"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/shopify"
)

// Service provides product-related operations.
type Service struct {
	shopifyClient shopify.Client
}

// NewService constructs a new product Service.
func NewService(client shopify.Client) *Service {
	return &Service{shopifyClient: client}
}

// GetProductsCount retrieves product count for a shop.
func (s *Service) GetProductsCount(ctx context.Context, shopSession *domain.Session) (int, error) {
	return s.shopifyClient.GetProductsCount(ctx, shopSession)
}

// CreateSampleProducts creates a fixed set of sample products.
func (s *Service) CreateSampleProducts(ctx context.Context, shopSession *domain.Session) (bool, error) {
	if shopSession == nil {
		return false, errors.New("nil session")
	}

	const productCreateMutation = `
mutation productCreate($input: ProductInput!) {
  productCreate(input: $input) {
    product {
      id
      title
    }
    userErrors {
      field
      message
    }
  }
}
`

	for i := 0; i < 5; i++ {
		vars := map[string]any{
			"input": map[string]any{
				"title":           fmt.Sprintf("Generated product (Go template) #%d", i+1),
				"descriptionHtml": "This is a sample product created by the Go Shopify app template.",
			},
		}

		var resp struct {
			Data struct {
				ProductCreate struct {
					Product struct {
						ID    string `json:"id"`
						Title string `json:"title"`
					} `json:"product"`
					UserErrors []struct {
						Field   []string `json:"field"`
						Message string   `json:"message"`
					} `json:"userErrors"`
				} `json:"productCreate"`
			} `json:"data"`
		}

		if err := s.shopifyClient.DoGraphQL(ctx, shopSession, productCreateMutation, vars, &resp); err != nil {
			return false, err
		}

		if len(resp.Data.ProductCreate.UserErrors) > 0 {
			ue := resp.Data.ProductCreate.UserErrors[0]
			return false, fmt.Errorf("productCreate error: %s", ue.Message)
		}
	}

	return true, nil
}
