// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package view

type (
	// Service is a service and its credit limiting switch.
	Service struct {
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
	}

	// ServiceDetail is a service with its API keys and plans, for the
	// admin.
	ServiceDetail struct {
		Service
		CreatedAt string          `json:"createdAt"`
		APIKeys   []ServiceAPIKey `json:"apiKeys"`
		// DefaultPlan is the plan of orgs on none of their own; null for
		// none.
		DefaultPlan *string `json:"defaultPlan"`
		Plans       []Plan  `json:"plans"`
	}

	// ListServicesResponse is the body of GET /api/v1/services.
	ListServicesResponse struct {
		Services []ServiceDetail `json:"services"`
	}

	// SetServiceDefaultsRequest is the body of PUT
	// /api/v1/services/{service}/defaults.
	SetServiceDefaultsRequest struct {
		// Plan is the default plan; omitted or null for none.
		Plan *string `json:"plan"`
	}

	// ServiceDefaults is a service's default plan.
	ServiceDefaults struct {
		Service     string  `json:"service"`
		DefaultPlan *string `json:"defaultPlan"`
	}

	// Plan is a named set of limits of a service.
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
	// /api/v1/services/{service}/plans/{plan}.
	SavePlanRequest struct {
		Limits *[]PlanLimit `json:"limits"`
	}

	// ServicePlan is a plan of a service.
	ServicePlan struct {
		Service string `json:"service"`
		Plan
	}

	// ListPlansResponse is the body of GET
	// /api/v1/services/{service}/plans.
	ListPlansResponse struct {
		Service string `json:"service"`
		Plans   []Plan `json:"plans"`
	}

	// AssignPlanRequest is the body of PUT /api/v1/orgs/{org}/plan and
	// PUT /api/v1/orgs/{org}/users/{user}/plan.
	AssignPlanRequest struct {
		Service string `json:"service"`
		// Plan is omitted or null to take the org or user off its own
		// plan.
		Plan *string `json:"plan"`
	}

	// PlanAssignment is the plan an org, or one user of it, is on.
	PlanAssignment struct {
		Service string `json:"service"`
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
		// Custom is false when the service's default plan applies.
		Custom  bool          `json:"custom"`
		Windows []WindowUsage `json:"windows"`
	}

	// ListOrgUsageResponse is the body of GET
	// /api/v1/services/{service}/orgs.
	ListOrgUsageResponse struct {
		Service string          `json:"service"`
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
	// /api/v1/services/{service}/users.
	ListUserUsageResponse struct {
		Service string      `json:"service"`
		Users   []UserUsage `json:"users"`
		// Truncated is true when more users match than are listed.
		Truncated bool `json:"truncated"`
	}

	// SetServiceEnabledRequest is the body of PUT
	// /api/v1/services/{service}/enabled.
	SetServiceEnabledRequest struct {
		Enabled *bool `json:"enabled"`
	}

	// CreateGrantRequest is the body of POST /api/v1/grants.
	CreateGrantRequest struct {
		// RequestID makes the grant safe to retry; topup.sh makes one when
		// it is empty.
		RequestID string `json:"requestId,omitempty"`
		Service   string `json:"service"`
		Org       string `json:"org"`
		User      string `json:"user"`
		Credits   int64  `json:"credits"`
	}

	// Grant is a bucket of extra credits an admin gave a user.
	Grant struct {
		ID        string `json:"id"`
		RequestID string `json:"requestId"`
		Service   string `json:"service"`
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
