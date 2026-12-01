// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package entity

import "time"

// Bucket kinds.
const (
	BucketKindMonthly BucketKind = "monthly"
	BucketKindGrant   BucketKind = "grant"
)

// Ledger entry kinds.
const (
	LedgerKindSpend   LedgerKind = "spend"
	LedgerKindRefund  LedgerKind = "refund"
	LedgerKindGrant   LedgerKind = "grant"
	LedgerKindRenewal LedgerKind = "renewal"
	// LedgerKindLimit resizes a user's monthly bucket after an admin
	// changed the org's limits.
	LedgerKindLimit  LedgerKind = "limit"
	LedgerKindExpiry LedgerKind = "expiry"
)

// Ledger entry actors.
const (
	ActorKindProduct   ActorKind = "product"
	ActorKindAdmin     ActorKind = "admin"
	ActorKindScheduler ActorKind = "scheduler"
)

// Charge refusals.
const (
	RefusalOrgLimit  Refusal = "org_limit"
	RefusalUserLimit Refusal = "user_limit"
	RefusalNoPlan    Refusal = "no_plan"
)

// Limit scopes.
const (
	LimitScopeOrg  LimitScope = "org"
	LimitScopeUser LimitScope = "user"
)

// Window types.
const (
	WindowFixed   WindowType = "fixed"
	WindowSession WindowType = "session"
)

// Period units.
const (
	PeriodHour  PeriodUnit = "hour"
	PeriodDay   PeriodUnit = "day"
	PeriodWeek  PeriodUnit = "week"
	PeriodMonth PeriodUnit = "month"
)

type (
	// BucketKind says where a bucket's credits came from.
	BucketKind string

	// LedgerKind says what changed a balance.
	LedgerKind string

	// ActorKind says who or what changed a balance.
	ActorKind string

	// Refusal says which limit refused a charge; empty means charged.
	Refusal string

	// LimitScope says who a plan limit caps: the whole org or each user.
	LimitScope string

	// WindowType says when a limit's window starts: on calendar
	// boundaries (fixed) or at the first charge after the last one ended
	// (session).
	WindowType string

	// PeriodUnit is the unit of a window's length.
	PeriodUnit string

	// Product is a product that charges credits, e.g. mesher or tmphost.
	Product struct {
		ID        int64
		Name      string
		Enabled   bool
		CreatedAt time.Time
		// DefaultPlanID is the plan of orgs the admin put on none; nil
		// means none.
		DefaultPlanID *int64
	}

	// Plan is a named set of limits of a product, e.g. pro or max.
	Plan struct {
		ID        int64
		ProductID int64
		Name      string
		// Limits are the plan's limits, org limits first; a plan without
		// any is unlimited.
		Limits    []PlanLimit
		CreatedAt time.Time
		UpdatedAt time.Time
	}

	// PlanLimit caps the credits an org, or each user, may spend from its
	// plan in a window of Count Units.
	PlanLimit struct {
		Scope   LimitScope
		Window  WindowType
		Unit    PeriodUnit
		Count   int32
		Credits int64
	}

	// WindowUsage is a limit and what was used of it in its window open
	// now.
	WindowUsage struct {
		Limit     PlanLimit
		Used      int64
		Remaining int64
		// StartedAt and ResetsAt are nil for a session window that has
		// not started.
		StartedAt *time.Time
		ResetsAt  *time.Time
	}

	// ProductAPIKey is a product's API key; only its hash is kept.
	ProductAPIKey struct {
		ID        int64
		ProductID int64
		Prefix    string
		KeyHash   string
		CreatedAt time.Time
		RevokedAt *time.Time
	}

	// CreditBucket is a lot of credits a user can spend, oldest first.
	CreditBucket struct {
		ID        int64
		ProductID int64
		OrgID     string
		UserID    string
		Kind      BucketKind
		Amount    int64
		Remaining int64
		CreatedAt time.Time
		ExpiresAt time.Time
	}

	// Charge is one spend a product asked for and its outcome.
	Charge struct {
		ID        int64
		ProductID int64
		RequestID string
		OrgID     string
		UserID    string
		// Credits is what was spent; 0 when refused.
		Credits   int64
		Operation string
		Refusal   Refusal
		// Balance is the user's unexpired grant credits after the charge.
		Balance int64
		// Available is what the user could spend after the charge; nil
		// while the plan has no limit.
		Available *int64
		CreatedAt time.Time
	}

	// Refund gives a charge's credits back.
	Refund struct {
		ID        int64
		ProductID int64
		RequestID string
		// ChargeRequestID is the request ID of the refunded charge.
		ChargeRequestID string
		OrgID           string
		UserID          string
		// Credits is what was given back; credits of expired buckets are
		// not.
		Credits   int64
		Operation string
		// Balance is the user's unexpired grant credits after the refund.
		Balance int64
		// Available is what the user could spend after the refund; nil
		// while the plan has no limit.
		Available *int64
		CreatedAt time.Time
	}

	// LedgerEntry is one change to a user's balance.
	LedgerEntry struct {
		ID        int64
		ProductID int64
		// ProductName is set where entries of several products are read.
		ProductName string
		// RequestID is the request that made the entry; empty on entries
		// the system makes.
		RequestID    string
		OrgID        string
		UserID       string
		Kind         LedgerKind
		Amount       int64
		BalanceAfter int64
		Actor        ActorKind
		Operation    string
		CreatedAt    time.Time
	}
)
