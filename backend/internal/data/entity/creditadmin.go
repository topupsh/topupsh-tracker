// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package entity

type (
	// SetServiceEnabledRequest switches credit limiting on or off for a
	// service.
	SetServiceEnabledRequest struct {
		ServiceName string
		Enabled     bool
	}

	// SetServiceEnabledResponse is the service after the switch.
	SetServiceEnabledResponse struct {
		Service Service
	}

	// CreateGrantRequest gives a user extra credits of a service.
	CreateGrantRequest struct {
		// RequestID makes the grant safe to retry; the controller makes one
		// when it is empty.
		RequestID   string
		ServiceName string
		OrgID       string
		UserID      string
		Credits     int64
	}

	// CreateGrantResponse is the new grant bucket and its ledger entry.
	CreateGrantResponse struct {
		Service     Service
		Bucket      CreditBucket
		LedgerEntry LedgerEntry
	}

	// SetServiceDefaultsRequest puts the orgs of a service that are on
	// no plan of their own on one of its plans.
	SetServiceDefaultsRequest struct {
		ServiceName string
		// Plan is the default plan's name; empty for none.
		Plan string
	}

	// SetServiceDefaultsResponse is the service after the change.
	SetServiceDefaultsResponse struct {
		Service Service
		Plan    string
	}

	// ListServicesRequest asks for every service.
	ListServicesRequest struct{}

	// ListServicesResponse is every service, ordered by name.
	ListServicesResponse struct {
		Services []ServiceWithKeys
	}

	// ServiceWithKeys is a service, its API keys, newest first, revoked
	// ones included, and its plans, ordered by name.
	ServiceWithKeys struct {
		Service Service
		APIKeys []ServiceAPIKey
		Plans   []Plan
	}

	// ListPlansRequest asks for a service's plans.
	ListPlansRequest struct {
		ServiceName string
	}

	// ListPlansResponse is the service's plans, ordered by name.
	ListPlansResponse struct {
		Service Service
		Plans   []Plan
	}

	// SavePlanRequest creates a service's plan, or replaces its limits.
	SavePlanRequest struct {
		ServiceName string
		Name        string
		Limits      []PlanLimit
	}

	// SavePlanResponse is the saved plan.
	SavePlanResponse struct {
		Service Service
		Plan    Plan
	}

	// DeletePlanRequest deletes a service's plan that nobody is on.
	DeletePlanRequest struct {
		ServiceName string
		Name        string
	}

	// DeletePlanResponse is empty.
	DeletePlanResponse struct{}

	// AssignPlanRequest puts an org, or one user of it, on a service's
	// plan.
	AssignPlanRequest struct {
		ServiceName string
		OrgID       string
		// UserID is empty to assign the whole org.
		UserID string
		// Plan is the plan's name; empty takes the org or user off its
		// own plan.
		Plan string
	}

	// AssignPlanResponse is the assignment made.
	AssignPlanResponse struct {
		Service Service
		OrgID   string
		UserID  string
		Plan    string
	}

	// ListOrgUsageRequest asks for a service's orgs.
	ListOrgUsageRequest struct {
		ServiceName string
	}

	// ListOrgUsageResponse is the service's orgs that are on a plan of
	// their own or have a window open, ordered by org.
	ListOrgUsageResponse struct {
		Service Service
		Orgs    []OrgUsage
	}

	// OrgUsage is an org's plan and its org windows open now.
	OrgUsage struct {
		OrgID string
		// Plan is the org's plan; empty for none.
		Plan string
		// Custom is whether the admin put the org on its plan; false
		// means the service's default applies.
		Custom  bool
		Windows []WindowUsage
	}

	// ListUserUsageRequest asks for a service's users, of one org when
	// OrgID is set.
	ListUserUsageRequest struct {
		ServiceName string
		OrgID       string
	}

	// ListUserUsageResponse is the users on a plan of their own, with a
	// window open or with unexpired grants, ordered by org and user.
	// Truncated is set when there were more than shown.
	ListUserUsageResponse struct {
		Service   Service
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
