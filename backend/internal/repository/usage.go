// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package repository

//go:generate mockgen -source=usage.go -destination=mocks/usage.go -package=mocks

import (
	"context"
	"sort"
	"time"

	"gorm.io/gorm"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

type (
	// UsageRepository reads what a product's orgs and users spent, for the
	// admin screens.
	UsageRepository interface {
		// ListOrgUsage returns every org of s that is on a plan of its own
		// or has a window open at at, its own or a user's, ordered by org.
		ListOrgUsage(ctx context.Context, s model.Product, at time.Time) ([]OrgUsage, error)
		// ListUserUsage returns up to limit users of s that are on a plan
		// of their own, have a window open at at or unexpired grants,
		// ordered by org and user. A non-empty orgID keeps that org's
		// users only.
		ListUserUsage(ctx context.Context, s model.Product, orgID string, at time.Time, limit int) ([]UserUsage, error)
	}

	// OrgUsage is an org's plan and its org windows.
	OrgUsage struct {
		OrgID string
		// Plan is the org's plan, or the product's default; nil for none.
		Plan *model.Plan
		// Custom is whether the admin put the org on its plan.
		Custom bool
		// Windows are the org limits of the plan with their windows.
		Windows []LimitWindow
	}

	// UserUsage is a user's plan, user windows and grants.
	UserUsage struct {
		OrgID  string
		UserID string
		// Plan is the user's plan: their own, their org's or the
		// default; nil for none.
		Plan *model.Plan
		// Custom is whether the admin put the user on a plan of their own.
		Custom bool
		// Windows are the user limits of the plan with their windows.
		Windows []LimitWindow
		// Grants is what is left of the user's unexpired grants.
		Grants int64
	}

	usageRepository struct {
		db *gorm.DB
	}
)

// NewUsageRepository returns a GORM-backed usage repository.
func NewUsageRepository(db *gorm.DB) UsageRepository {
	return &usageRepository{db: db}
}

func (r *usageRepository) ListOrgUsage(ctx context.Context, s model.Product, at time.Time) ([]OrgUsage, error) {
	var orgs []OrgUsage
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ids []int64
		if err := tx.Raw(`SELECT org_mapping_id FROM plan_assignments WHERE product_id = ? AND user_mapping_id = 0
			UNION SELECT org_mapping_id FROM window_usages WHERE product_id = ? AND started_at <= ? AND resets_at > ?`,
			s.ID, s.ID, at, at).Scan(&ids).Error; err != nil {
			return err
		}
		ms, err := externalIDs(tx, s.ID, ids)
		if err != nil {
			return err
		}
		orgs = make([]OrgUsage, 0, len(ids))
		for _, id := range ids {
			sp, custom, err := assignedPlans(tx, s, id, 0)
			if err != nil {
				return err
			}
			var limits []model.PlanLimit
			if sp.Org != nil {
				limits = SubjectPlans{Org: sp.Org}.Limits()
			}
			windows, err := limitWindows(tx, s.ID, id, 0, limits, at)
			if err != nil {
				return err
			}
			orgs = append(orgs, OrgUsage{OrgID: ms[id].OrgID, Plan: sp.Org, Custom: custom, Windows: windows})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(orgs, func(i, j int) bool { return orgs[i].OrgID < orgs[j].OrgID })
	return orgs, nil
}

func (r *usageRepository) ListUserUsage(ctx context.Context, s model.Product, orgID string, at time.Time, limit int) ([]UserUsage, error) {
	var users []UserUsage
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		orgFilter, args := "", []any{s.ID, s.ID, at, at, s.ID, at}
		if orgID != "" {
			orgFilter = " AND org_mapping_id = ?"
			org := OrgMappingID(s.ID, orgID)
			args = []any{s.ID, org, s.ID, at, at, org, s.ID, at, org}
		}
		var subjects []struct {
			OrgMappingID  int64
			UserMappingID int64
			OrgID         string
			UserID        string
		}
		if err := tx.Raw(`SELECT u.org_mapping_id, u.user_mapping_id, m.org_id, m.user_id FROM (
				SELECT org_mapping_id, user_mapping_id FROM plan_assignments WHERE product_id = ? AND user_mapping_id <> 0`+orgFilter+`
				UNION SELECT org_mapping_id, user_mapping_id FROM window_usages WHERE product_id = ? AND user_mapping_id <> 0 AND started_at <= ? AND resets_at > ?`+orgFilter+`
				UNION SELECT org_mapping_id, user_mapping_id FROM credit_buckets WHERE product_id = ? AND expires_at > ? AND remaining > 0`+orgFilter+`
			) u JOIN external_id_mappings m ON m.product_id = ? AND m.mapping_id = u.user_mapping_id AND m.user_id <> ''
			ORDER BY m.org_id, m.user_id LIMIT ?`, append(args, s.ID, limit)...).Scan(&subjects).Error; err != nil {
			return err
		}
		users = make([]UserUsage, 0, len(subjects))
		for _, sub := range subjects {
			sp, custom, err := assignedPlans(tx, s, sub.OrgMappingID, sub.UserMappingID)
			if err != nil {
				return err
			}
			var limits []model.PlanLimit
			if sp.User != nil {
				limits = SubjectPlans{User: sp.User}.Limits()
			}
			windows, err := limitWindows(tx, s.ID, sub.OrgMappingID, sub.UserMappingID, limits, at)
			if err != nil {
				return err
			}
			u := UserUsage{OrgID: sub.OrgID, UserID: sub.UserID, Plan: sp.User, Custom: custom, Windows: windows}
			if err := tx.Model(&model.CreditBucket{}).
				Where("product_id = ? AND org_mapping_id = ? AND user_mapping_id = ? AND expires_at > ?", s.ID, sub.OrgMappingID, sub.UserMappingID, at).
				Select("COALESCE(SUM(remaining), 0)").Scan(&u.Grants).Error; err != nil {
				return err
			}
			users = append(users, u)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return users, nil
}

// assignedPlans reads the plans of an org, or of a user of it when user is
// not 0, and whether the admin put that org or user on its own plan.
func assignedPlans(q *gorm.DB, s model.Product, org, user int64) (SubjectPlans, bool, error) {
	sp, err := subjectPlans(q, s, org, user)
	if err != nil {
		return SubjectPlans{}, false, err
	}
	var n int64
	err = q.Model(&model.PlanAssignment{}).Where("product_id = ? AND org_mapping_id = ? AND user_mapping_id = ?", s.ID, org, user).Count(&n).Error
	return sp, n > 0, err
}
