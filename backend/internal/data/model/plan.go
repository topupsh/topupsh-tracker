// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package model

import "time"

// Limit scopes.
const (
	// LimitScopeInvalid is no scope.
	LimitScopeInvalid LimitScope = iota
	// LimitScopeOrg caps what all users of an org spend together.
	LimitScopeOrg
	// LimitScopeUser caps what each user spends.
	LimitScopeUser
)

// Window types.
const (
	// WindowTypeInvalid is no type.
	WindowTypeInvalid WindowType = iota
	// WindowTypeFixed windows start on UTC calendar boundaries: N hours or
	// days counted from the Unix epoch, N weeks from Monday 00:00 or N
	// months from the 1st.
	WindowTypeFixed
	// WindowTypeSession windows start at the first charge after the
	// previous window ended and last N units.
	WindowTypeSession
)

// Period units.
const (
	// PeriodUnitInvalid is no unit.
	PeriodUnitInvalid PeriodUnit = iota
	PeriodUnitHour
	PeriodUnitDay
	PeriodUnitWeek
	PeriodUnitMonth
)

type (
	// LimitScope is who a plan limit caps, stored as a smallint; 0 is no
	// scope.
	LimitScope uint8

	// WindowType is when a limit's window starts, stored as a smallint; 0
	// is no type.
	WindowType uint8

	// PeriodUnit is the unit of a window's length, stored as a smallint; 0
	// is no unit.
	PeriodUnit uint8

	// Plan is a named set of limits of a service, e.g. pro or max.
	Plan struct {
		ID        int64 `gorm:"primaryKey;autoIncrement:false"`
		CreatedAt time.Time
		UpdatedAt time.Time
		ServiceID int64  `gorm:"uniqueIndex:idx_plans_service_name;not null"`
		Name      string `gorm:"type:varchar(64);uniqueIndex:idx_plans_service_name;not null"`
		// Limits are the plan's limits, read with the plan; they are
		// stored in plan_limits.
		Limits []PlanLimit `gorm:"-"`
	}

	// PlanLimit caps the credits an org or each user may spend from its
	// plan in one window. A plan without a limit for a window leaves that
	// window unlimited.
	PlanLimit struct {
		ID          int64      `gorm:"primaryKey;autoIncrement:false"`
		PlanID      int64      `gorm:"uniqueIndex:idx_plan_limits_window;not null"`
		LimitScope  LimitScope `gorm:"type:smallint;uniqueIndex:idx_plan_limits_window;not null"`
		WindowType  WindowType `gorm:"type:smallint;uniqueIndex:idx_plan_limits_window;not null"`
		PeriodUnit  PeriodUnit `gorm:"type:smallint;uniqueIndex:idx_plan_limits_window;not null"`
		PeriodCount int32      `gorm:"type:integer;uniqueIndex:idx_plan_limits_window;not null"`
		Credits     int64      `gorm:"not null"`
	}

	// PlanAssignment puts an org, or one user of it, on a plan of a
	// service. A user's own assignment overrides its org's.
	PlanAssignment struct {
		ID           int64 `gorm:"primaryKey;autoIncrement:false"`
		CreatedAt    time.Time
		UpdatedAt    time.Time
		ServiceID    int64 `gorm:"uniqueIndex:idx_plan_assignments_subject;not null"`
		OrgMappingID int64 `gorm:"uniqueIndex:idx_plan_assignments_subject;not null"`
		// UserMappingID is 0 on the org's own assignment.
		UserMappingID int64 `gorm:"uniqueIndex:idx_plan_assignments_subject;not null"`
		PlanID        int64 `gorm:"index;not null"`
	}

	// WindowUsage is the plan credits an org, or one user of it, spent in
	// one window. It is keyed by the window's shape, not by the plan, so
	// changing plans keeps what was used in the current window.
	WindowUsage struct {
		ID           int64 `gorm:"primaryKey;autoIncrement:false"`
		ServiceID    int64 `gorm:"uniqueIndex:idx_window_usages_window,priority:1;not null"`
		OrgMappingID int64 `gorm:"uniqueIndex:idx_window_usages_window,priority:2;not null"`
		// UserMappingID is 0 on an org limit's window.
		UserMappingID int64      `gorm:"uniqueIndex:idx_window_usages_window,priority:3;not null"`
		WindowType    WindowType `gorm:"type:smallint;uniqueIndex:idx_window_usages_window,priority:4;not null"`
		PeriodUnit    PeriodUnit `gorm:"type:smallint;uniqueIndex:idx_window_usages_window,priority:5;not null"`
		PeriodCount   int32      `gorm:"type:integer;uniqueIndex:idx_window_usages_window,priority:6;not null"`
		StartedAt     time.Time  `gorm:"uniqueIndex:idx_window_usages_window,priority:7;not null"`
		ResetsAt      time.Time  `gorm:"not null"`
		Used          int64      `gorm:"not null;check:chk_window_usages_used,used >= 0"`
	}

	// WindowSpend is the plan credits a spend entry counted against one
	// window, so a refund can give them back to the same window.
	WindowSpend struct {
		ID       int64 `gorm:"primaryKey;autoIncrement:false"`
		EntryID  int64 `gorm:"index;not null"`
		WindowID int64 `gorm:"not null"`
		Credits  int64 `gorm:"not null"`
	}
)
