// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package entity

type (
	// SetProductEnabledRequest switches credit limiting on or off for a
	// product.
	SetProductEnabledRequest struct {
		ProductName string
		Enabled     bool
	}

	// SetProductEnabledResponse is the product after the switch.
	SetProductEnabledResponse struct {
		Product Product
	}

	// CreateGrantRequest gives a user extra credits of a product.
	CreateGrantRequest struct {
		// RequestID makes the grant safe to retry; the controller makes one
		// when it is empty.
		RequestID   string
		ProductName string
		// CallerProductID is the product whose API key made the call; a key
		// manages only its own product. 0 for the root admin.
		CallerProductID int64
		OrgID           string
		UserID          string
		Credits         int64
	}

	// CreateGrantResponse is the new grant bucket and its ledger entry.
	CreateGrantResponse struct {
		Product     Product
		Bucket      CreditBucket
		LedgerEntry LedgerEntry
	}

	// SetProductDefaultsRequest puts the orgs of a product that are on
	// no plan of their own on one of its plans.
	SetProductDefaultsRequest struct {
		ProductName string
		// CallerProductID is the product whose API key made the call; a key
		// manages only its own product. 0 for the root admin.
		CallerProductID int64
		// Plan is the default plan's name; empty for none.
		Plan string
	}

	// SetProductDefaultsResponse is the product after the change.
	SetProductDefaultsResponse struct {
		Product Product
		Plan    string
	}

	// ListProductsRequest asks for every product.
	ListProductsRequest struct{}

	// ListProductsResponse is every product, ordered by name.
	ListProductsResponse struct {
		Products []ProductWithKeys
	}

	// ProductWithKeys is a product, its API keys, newest first, revoked
	// ones included, and its plans, ordered by name.
	ProductWithKeys struct {
		Product Product
		APIKeys []ProductAPIKey
		Plans   []Plan
	}

	// ListPlansRequest asks for a product's plans.
	ListPlansRequest struct {
		ProductName string
		// CallerProductID is the product whose API key made the call; a key
		// manages only its own product. 0 for the root admin.
		CallerProductID int64
	}

	// ListPlansResponse is the product's plans, ordered by name.
	ListPlansResponse struct {
		Product Product
		Plans   []Plan
	}

	// SavePlanRequest creates a product's plan, or replaces its limits.
	SavePlanRequest struct {
		ProductName string
		// CallerProductID is the product whose API key made the call; a key
		// manages only its own product. 0 for the root admin.
		CallerProductID int64
		Name            string
		Limits          []PlanLimit
	}

	// SavePlanResponse is the saved plan.
	SavePlanResponse struct {
		Product Product
		Plan    Plan
	}

	// DeletePlanRequest deletes a product's plan that nobody is on.
	DeletePlanRequest struct {
		ProductName string
		// CallerProductID is the product whose API key made the call; a key
		// manages only its own product. 0 for the root admin.
		CallerProductID int64
		Name            string
	}

	// DeletePlanResponse is empty.
	DeletePlanResponse struct{}

	// AssignPlanRequest puts an org, or one user of it, on a product's
	// plan.
	AssignPlanRequest struct {
		ProductName string
		// CallerProductID is the product whose API key made the call; a key
		// manages only its own product. 0 for the root admin.
		CallerProductID int64
		OrgID           string
		// UserID is empty to assign the whole org.
		UserID string
		// Plan is the plan's name; empty takes the org or user off its
		// own plan.
		Plan string
	}

	// AssignPlanResponse is the assignment made.
	AssignPlanResponse struct {
		Product Product
		OrgID   string
		UserID  string
		Plan    string
	}

	// ListOrgUsageRequest asks for a product's orgs.
	ListOrgUsageRequest struct {
		ProductName string
	}

	// ListOrgUsageResponse is the product's orgs that are on a plan of
	// their own or have a window open, ordered by org.
	ListOrgUsageResponse struct {
		Product Product
		Orgs    []OrgUsage
	}

	// OrgUsage is an org's plan and its org windows open now.
	OrgUsage struct {
		OrgID string
		// Plan is the org's plan; empty for none.
		Plan string
		// Custom is whether the admin put the org on its plan; false
		// means the product's default applies.
		Custom  bool
		Windows []WindowUsage
	}

	// ListUserUsageRequest asks for a product's users, of one org when
	// OrgID is set.
	ListUserUsageRequest struct {
		ProductName string
		OrgID       string
	}

	// ListUserUsageResponse is the users on a plan of their own, with a
	// window open or with unexpired grants, ordered by org and user.
	// Truncated is set when there were more than shown.
	ListUserUsageResponse struct {
		Product   Product
		Users     []UserUsage
		Truncated bool
	}

	// UserUsage is a user's plan, user windows open now and grants.
	UserUsage struct {
		OrgID  string
		UserID string
		// Plan is the user's plan; empty for none.
		Plan string
		// Custom is whether the admin put the user on a plan of their own.
		Custom  bool
		Windows []WindowUsage
		// Grants is what is left of the user's unexpired grants.
		Grants int64
	}
)
