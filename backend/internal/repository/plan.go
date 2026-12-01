// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package repository

//go:generate mockgen -source=plan.go -destination=mocks/plan.go -package=mocks

import (
	"context"
	"errors"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

// ErrPlanInUse is returned when deleting a plan that an org or user is on
// or that is its product's default.
const ErrPlanInUse errstr = "plan is in use"

type (
	// PlanRepository persists a product's plans and who is on them.
	PlanRepository interface {
		// ListPlans returns the product's plans with their limits, ordered
		// by name.
		ListPlans(ctx context.Context, productID int64) ([]model.Plan, error)
		// SavePlan creates the plan named p.Name of p.ProductID, with p.ID,
		// or updates it, and replaces its limits with p.Limits. nextID
		// gives the limits' IDs. It returns ErrNotFound for an unknown
		// product.
		SavePlan(ctx context.Context, p model.Plan, nextID func() int64) (model.Plan, error)
		// DeletePlan deletes the product's plan named name and its limits.
		// It returns ErrNotFound for an unknown product or plan and
		// ErrPlanInUse for a plan an org or user is on or that is the
		// product's default.
		DeletePlan(ctx context.Context, productID int64, name string) error
		// AssignPlan puts the org, or one user of it when userID is not
		// empty, on the product's plan named plan, at at; an empty plan
		// takes the org or user off its plan. nextID gives the IDs of the
		// assignment and of new mappings. It returns ErrNotFound for an
		// unknown product or plan.
		AssignPlan(ctx context.Context, productID int64, orgID, userID, plan string, at time.Time, nextID func() int64) error
		// SetDefaultPlan puts the orgs of the product that are on no plan
		// of their own on its plan named plan; an empty plan puts them on
		// none. It returns ErrNotFound for an unknown product or plan.
		SetDefaultPlan(ctx context.Context, productID int64, plan string) (model.Product, error)
	}

	planRepository struct {
		db *gorm.DB
	}
)

// NewPlanRepository returns a GORM-backed plan repository.
func NewPlanRepository(db *gorm.DB) PlanRepository {
	return &planRepository{db: db}
}

func (r *planRepository) ListPlans(ctx context.Context, productID int64) ([]model.Plan, error) {
	db := r.db.WithContext(ctx)
	var plans []model.Plan
	if err := db.Where("product_id = ?", productID).Order("name").Find(&plans).Error; err != nil {
		return nil, err
	}
	ids := make([]int64, len(plans))
	for i, p := range plans {
		ids[i] = p.ID
	}
	limits, err := planLimits(db, ids...)
	if err != nil {
		return nil, err
	}
	for i := range plans {
		plans[i].Limits = limits[plans[i].ID]
	}
	return plans, nil
}

func (r *planRepository) SavePlan(ctx context.Context, p model.Plan, nextID func() int64) (model.Plan, error) {
	var saved model.Plan
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Charges read the limits under the product lock, so none sees a
		// plan with half of its new limits.
		if _, err := lockProduct(tx, p.ProductID); err != nil {
			return err
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "product_id"}, {Name: "name"}},
			DoUpdates: clause.AssignmentColumns([]string{"updated_at"}),
		}).Create(&p).Error; err != nil {
			return err
		}
		if err := tx.Where("product_id = ? AND name = ?", p.ProductID, p.Name).First(&saved).Error; err != nil {
			return err
		}
		if err := tx.Where("plan_id = ?", saved.ID).Delete(&model.PlanLimit{}).Error; err != nil {
			return err
		}
		saved.Limits = make([]model.PlanLimit, len(p.Limits))
		for i, l := range p.Limits {
			l.ID, l.PlanID = nextID(), saved.ID
			saved.Limits[i] = l
		}
		if len(saved.Limits) == 0 {
			return nil
		}
		// Select writes credits even when they are 0.
		return tx.Select("*").Create(&saved.Limits).Error
	})
	if err != nil {
		return model.Plan{}, err
	}
	sortLimits(saved.Limits)
	return saved, nil
}

func (r *planRepository) DeletePlan(ctx context.Context, productID int64, name string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		s, err := lockProduct(tx, productID)
		if err != nil {
			return err
		}
		p, err := findPlan(tx, productID, name)
		if err != nil {
			return err
		}
		if s.DefaultPlanID != nil && *s.DefaultPlanID == p.ID {
			return ErrPlanInUse
		}
		var n int64
		if err := tx.Model(&model.PlanAssignment{}).Where("plan_id = ?", p.ID).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return ErrPlanInUse
		}
		if err := tx.Where("plan_id = ?", p.ID).Delete(&model.PlanLimit{}).Error; err != nil {
			return err
		}
		return tx.Delete(&p).Error
	})
}

func (r *planRepository) AssignPlan(ctx context.Context, productID int64, orgID, userID, plan string, at time.Time, nextID func() int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockProduct(tx, productID); err != nil {
			return err
		}
		org, err := mapOrg(tx, nextID, productID, orgID)
		if err != nil {
			return err
		}
		var user int64
		if userID != "" {
			if org, user, err = mapUser(tx, nextID, productID, orgID, userID); err != nil {
				return err
			}
		}
		subject := tx.Where("product_id = ? AND org_mapping_id = ? AND user_mapping_id = ?", productID, org, user)
		if plan == "" {
			return subject.Delete(&model.PlanAssignment{}).Error
		}
		p, err := findPlan(tx, productID, plan)
		if err != nil {
			return err
		}
		return tx.Select("*").Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "product_id"}, {Name: "org_mapping_id"}, {Name: "user_mapping_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"plan_id", "updated_at"}),
		}).Create(&model.PlanAssignment{
			ID: nextID(), CreatedAt: at, UpdatedAt: at, ProductID: productID, OrgMappingID: org, UserMappingID: user, PlanID: p.ID,
		}).Error
	})
}

func (r *planRepository) SetDefaultPlan(ctx context.Context, productID int64, plan string) (model.Product, error) {
	var s model.Product
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		if s, err = lockProduct(tx, productID); err != nil {
			return err
		}
		s.DefaultPlanID = nil
		if plan != "" {
			p, err := findPlan(tx, productID, plan)
			if err != nil {
				return err
			}
			s.DefaultPlanID = &p.ID
		}
		// A map writes NULL, which GORM skips in a struct.
		return tx.Model(&s).Updates(map[string]any{"default_plan_id": s.DefaultPlanID}).Error
	})
	if err != nil {
		return model.Product{}, err
	}
	return s, nil
}

// findPlan returns the product's plan named name, without its limits.
func findPlan(q *gorm.DB, productID int64, name string) (model.Plan, error) {
	var p model.Plan
	err := q.Where("product_id = ? AND name = ?", productID, name).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Plan{}, ErrNotFound
	}
	return p, err
}

// planLimits returns the limits of the plans ids, by plan.
func planLimits(q *gorm.DB, ids ...int64) (map[int64][]model.PlanLimit, error) {
	byPlan := make(map[int64][]model.PlanLimit, len(ids))
	if len(ids) == 0 {
		return byPlan, nil
	}
	var limits []model.PlanLimit
	if err := q.Where("plan_id IN ?", ids).Find(&limits).Error; err != nil {
		return nil, err
	}
	sortLimits(limits)
	for _, l := range limits {
		byPlan[l.PlanID] = append(byPlan[l.PlanID], l)
	}
	return byPlan, nil
}

// SubjectPlans are the plans of one user: the user's own and the org's.
type SubjectPlans struct {
	// User is the user's plan: their own, else their org's. Its user
	// limits apply; nil means no plan.
	User *model.Plan
	// Org is the org's plan: its own, else the product's default. Its org
	// limits apply; nil means no plan.
	Org *model.Plan
}

// Limits are the limits that apply to the user: the org limits of the
// org's plan, then the user limits of the user's plan.
func (sp SubjectPlans) Limits() []model.PlanLimit {
	var limits []model.PlanLimit
	if sp.Org != nil {
		for _, l := range sp.Org.Limits {
			if l.LimitScope == model.LimitScopeOrg {
				limits = append(limits, l)
			}
		}
	}
	if sp.User != nil {
		for _, l := range sp.User.Limits {
			if l.LimitScope == model.LimitScopeUser {
				limits = append(limits, l)
			}
		}
	}
	return limits
}

// subjectPlans reads the plans of a user of s's org, by their mapping IDs,
// with their limits; a zero user reads the org's only.
func subjectPlans(q *gorm.DB, s model.Product, org, user int64) (SubjectPlans, error) {
	var as []model.PlanAssignment
	if err := q.Where("product_id = ? AND org_mapping_id = ? AND user_mapping_id IN ?", s.ID, org, []int64{0, user}).
		Find(&as).Error; err != nil {
		return SubjectPlans{}, err
	}
	orgPlan, userPlan := s.DefaultPlanID, (*int64)(nil)
	for _, a := range as {
		if a.UserMappingID == 0 {
			orgPlan = &a.PlanID
		} else {
			userPlan = &a.PlanID
		}
	}
	if userPlan == nil {
		userPlan = orgPlan
	}
	var ids []int64
	for _, id := range []*int64{orgPlan, userPlan} {
		if id != nil {
			ids = append(ids, *id)
		}
	}
	var plans []model.Plan
	if len(ids) > 0 {
		if err := q.Where("id IN ?", ids).Find(&plans).Error; err != nil {
			return SubjectPlans{}, err
		}
	}
	limits, err := planLimits(q, ids...)
	if err != nil {
		return SubjectPlans{}, err
	}
	var sp SubjectPlans
	for i := range plans {
		p := &plans[i]
		p.Limits = limits[p.ID]
		if orgPlan != nil && *orgPlan == p.ID {
			sp.Org = p
		}
		if userPlan != nil && *userPlan == p.ID {
			sp.User = p
		}
	}
	return sp, nil
}

// sortLimits orders limits org first, then by window length.
func sortLimits(limits []model.PlanLimit) {
	slices.SortFunc(limits, func(a, b model.PlanLimit) int {
		switch {
		case a.LimitScope != b.LimitScope:
			return int(a.LimitScope) - int(b.LimitScope)
		case a.PeriodUnit != b.PeriodUnit:
			return int(a.PeriodUnit) - int(b.PeriodUnit)
		case a.PeriodCount != b.PeriodCount:
			return int(a.PeriodCount) - int(b.PeriodCount)
		default:
			return int(a.WindowType) - int(b.WindowType)
		}
	})
}
