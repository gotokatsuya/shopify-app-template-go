package billing

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gotokatsuya/shopify-app-template-go/web/internal/config"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/domain"
	"github.com/gotokatsuya/shopify-app-template-go/web/internal/infrastructure/shopify"
)

// Service handles billing verification and setup.
type Service struct {
	cfg           *config.Config
	shopifyClient shopify.Client
}

// NewService constructs a billing Service.
func NewService(cfg *config.Config, client shopify.Client) *Service {
	return &Service{cfg: cfg, shopifyClient: client}
}

// EnsureActiveBilling checks billing status and returns whether a redirect is needed.
func (s *Service) EnsureActiveBilling(ctx context.Context, shopSession *domain.Session) (bool, string, error) {
	if !s.cfg.BillingEnabled {
		return false, "", nil
	}

	if shopSession == nil {
		return false, "", errors.New("nil session")
	}

	const activeSubsQuery = `
{
  currentAppInstallation {
    activeSubscriptions {
      name
      status
      returnUrl
    }
  }
}
`
	var queryResp struct {
		Data struct {
			CurrentAppInstallation struct {
				ActiveSubscriptions []struct {
					Name      string `json:"name"`
					Status    string `json:"status"`
					ReturnURL string `json:"returnUrl"`
				} `json:"activeSubscriptions"`
			} `json:"currentAppInstallation"`
		} `json:"data"`
	}

	if err := s.shopifyClient.DoGraphQL(ctx, shopSession, activeSubsQuery, nil, &queryResp); err != nil {
		return false, "", err
	}

	for _, sub := range queryResp.Data.CurrentAppInstallation.ActiveSubscriptions {
		if strings.EqualFold(sub.Name, s.cfg.BillingPlanName) && strings.EqualFold(sub.Status, "ACTIVE") {
			return false, "", nil
		}
	}

	// No active subscription; create one.
	returnURL := strings.TrimSuffix(s.cfg.AppURL, "/") + s.cfg.BillingReturnPath
	vars := map[string]any{
		"name":      s.cfg.BillingPlanName,
		"returnUrl": returnURL,
		"lineItems": []map[string]any{
			{
				"plan": map[string]any{
					"appRecurringPricingDetails": map[string]any{
						"price": map[string]any{
							"amount":       s.cfg.BillingPrice,
							"currencyCode": "USD",
						},
					},
				},
			},
		},
	}
	if s.cfg.BillingTrialDays > 0 {
		vars["trialDays"] = s.cfg.BillingTrialDays
	}

	const subscriptionMutation = `
mutation appSubscriptionCreate($name: String!, $lineItems: [AppSubscriptionLineItemInput!]!, $returnUrl: URL!, $trialDays: Int) {
  appSubscriptionCreate(
    name: $name
    lineItems: $lineItems
    returnUrl: $returnUrl
    trialDays: $trialDays
  ) {
    userErrors {
      field
      message
    }
    confirmationUrl
    appSubscription {
      id
      name
    }
  }
}
`

	var mutationResp struct {
		Data struct {
			AppSubscriptionCreate struct {
				UserErrors []struct {
					Field   []string `json:"field"`
					Message string   `json:"message"`
				} `json:"userErrors"`
				ConfirmationURL string `json:"confirmationUrl"`
			} `json:"appSubscriptionCreate"`
		} `json:"data"`
	}

	if err := s.shopifyClient.DoGraphQL(ctx, shopSession, subscriptionMutation, vars, &mutationResp); err != nil {
		return false, "", err
	}

	if len(mutationResp.Data.AppSubscriptionCreate.UserErrors) > 0 {
		ue := mutationResp.Data.AppSubscriptionCreate.UserErrors[0]
		return false, "", fmt.Errorf("billing user error: %s", ue.Message)
	}

	if mutationResp.Data.AppSubscriptionCreate.ConfirmationURL == "" {
		return false, "", errors.New("missing confirmation URL from billing response")
	}

	return true, mutationResp.Data.AppSubscriptionCreate.ConfirmationURL, nil
}
