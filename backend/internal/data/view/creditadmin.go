// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package view

type (
	// Product is a product and its credit limiting switch.
	Product struct {
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
	}

	// ProductDetail is a product with its API keys and plans, for the
	// admin.
	ProductDetail struct {
		Product
		CreatedAt string          `json:"createdAt"`
		APIKeys   []ProductAPIKey `json:"apiKeys"`
		// DefaultPlan is the plan of orgs on none of their own; null for
		// none.
		DefaultPlan *string `json:"defaultPlan"`
		Plans       []Plan  `json:"plans"`
	}

	// ListProductsResponse is the body of GET /api/v1/products.
	ListProductsResponse struct {
		Products []ProductDetail `json:"products"`
	}

	// SetProductDefaultsRequest is the body of PUT
	// /api/v1/products/{product}/defaults.
	SetProductDefaultsRequest struct {
		// Plan is the default plan; omitted or null for none.
		Plan *string `json:"plan"`
	}

	// ProductDefaults is a product's default plan.
	ProductDefaults struct {
		Product     string  `json:"product"`
		DefaultPlan *string `json:"defaultPlan"`
	}

	// Plan is a named set of limits of a product.
	Plan struct {
		Name string `json:"name"`
		// Limits are the plan's limits, org limits first; an empty list
		// is no limit.
		Limits    []PlanLimit `json:"limits"`
		CreatedAt string      `json:"createdAt"`
		UpdatedAt string      `json:"updatedAt"`
	}

	// PlanLimit caps the credits the whole org (scope "org") or each user
	// ("user") may spend in a window of count units: "fixed" windows
	// start on UTC calendar boundaries, "session" windows at the first
	// charge after the last one ended.
	PlanLimit struct {
		Scope   string `json:"scope"`
		Window  string `json:"window"`
		Unit    string `json:"unit"`
		Count   int32  `json:"count"`
		Credits int64  `json:"credits"`
	}

	// SavePlanRequest is the body of PUT
	// /api/v1/products/{product}/plans/{plan}.
	SavePlanRequest struct {
		Limits *[]PlanLimit `json:"limits"`
	}

	// ProductPlan is a plan of a product.
	ProductPlan struct {
		Product string `json:"product"`
		Plan
	}

	// ListPlansResponse is the body of GET
	// /api/v1/products/{product}/plans.
	ListPlansResponse struct {
		Product string `json:"product"`
		Plans   []Plan `json:"plans"`
	}

	// AssignPlanRequest is the body of PUT /api/v1/orgs/{org}/plan and
	// PUT /api/v1/orgs/{org}/users/{user}/plan.
	AssignPlanRequest struct {
		Product string `json:"product"`
		// Plan is omitted or null to take the org or user off its own
		// plan.
		Plan *string `json:"plan"`
	}

	// PlanAssignment is the plan an org, or one user of it, is on.
	PlanAssignment struct {
		Product string `json:"product"`
		Org     string `json:"org"`
		User    string `json:"user,omitempty"`
		// Plan is null when the org or user is on no plan of its own.
		Plan *string `json:"plan"`
	}

	// WindowUsage is a plan limit and what was used of it in its window
	// open now.
	WindowUsage struct {
		PlanLimit
		Used      int64 `json:"used"`
		Remaining int64 `json:"remaining"`
		// StartedAt and ResetsAt are null for a session window that has
		// not started.
		StartedAt *string `json:"startedAt"`
		ResetsAt  *string `json:"resetsAt"`
	}

	// AdminOrgUsage is an org's plan and its org windows open now.
	AdminOrgUsage struct {
		Org string `json:"org"`
		// Plan is null when the org is on no plan.
		Plan *string `json:"plan"`
		// Custom is false when the product's default plan applies.
		Custom  bool          `json:"custom"`
		Windows []WindowUsage `json:"windows"`
	}

	// ListOrgUsageResponse is the body of GET
	// /api/v1/products/{product}/orgs.
	ListOrgUsageResponse struct {
		Product string          `json:"product"`
		Orgs    []AdminOrgUsage `json:"orgs"`
	}

	// UserUsage is a user's plan, user windows open now and grants.
	UserUsage struct {
		Org  string `json:"org"`
		User string `json:"user"`
		// Plan is null when the user is on no plan.
		Plan *string `json:"plan"`
		// Custom is true when the user is on a plan of their own.
		Custom  bool          `json:"custom"`
		Windows []WindowUsage `json:"windows"`
		Grants  int64         `json:"grants"`
	}

	// ListUserUsageResponse is the body of GET
	// /api/v1/products/{product}/users.
	ListUserUsageResponse struct {
		Product string      `json:"product"`
		Users   []UserUsage `json:"users"`
		// Truncated is true when more users match than are listed.
		Truncated bool `json:"truncated"`
	}

	// SetProductEnabledRequest is the body of PUT
	// /api/v1/products/{product}/enabled.
	SetProductEnabledRequest struct {
		Enabled *bool `json:"enabled"`
	}

	// CreateGrantRequest is the body of POST /api/v1/grants.
	CreateGrantRequest struct {
		// RequestID makes the grant safe to retry; topup.sh makes one when
		// it is empty.
		RequestID string `json:"requestId,omitempty"`
		Product   string `json:"product"`
		Org       string `json:"org"`
		User      string `json:"user"`
		Credits   int64  `json:"credits"`
	}

	// Grant is a bucket of extra credits an admin gave a user.
	Grant struct {
		ID        string `json:"id"`
		RequestID string `json:"requestId"`
		Product   string `json:"product"`
		Org       string `json:"org"`
		User      string `json:"user"`
		Credits   int64  `json:"credits"`
		Remaining int64  `json:"remaining"`
		CreatedAt string `json:"createdAt"`
		ExpiresAt string `json:"expiresAt"`
		// BalanceAfter is the user's unexpired credits with the grant.
		BalanceAfter int64 `json:"balanceAfter"`
	}
)
