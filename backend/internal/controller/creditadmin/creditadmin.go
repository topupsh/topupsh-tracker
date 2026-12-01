// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

// Package creditadmin holds the credit settings: the per-product switch,
// plans, default plans, plan assignments and grants. The root admin changes
// all of them; a product's API key manages its own product's plans,
// default plan, plan assignments and grants.
package creditadmin

//go:generate mockgen -source=creditadmin.go -destination=mocks/creditadmin.go -package=mocks

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
	mappermodel "github.com/topupsh/topupsh-tracker/backend/internal/mapper/model"
	"github.com/topupsh/topupsh-tracker/backend/internal/repository"
	"github.com/topupsh/topupsh-tracker/backend/internal/service/idgen"
)

// _maxSubjectLen is the longest org or user ID a product may use.
const _maxSubjectLen = 64

// _maxRequestIDLen is the longest request ID a grant may have.
const _maxRequestIDLen = 32

// MaxUsageUsers is the most users ListUserUsage returns.
const MaxUsageUsers = 500

// Plan limits.
const (
	// MaxPlanLimits is the most limits a plan has.
	MaxPlanLimits = 16
	// MaxPeriodCount is the most units a limit's window lasts.
	MaxPeriodCount = 1000
)

// _planName is what a plan's name may be: it goes in URL paths.
var _planName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

const (
	// ErrProductNotFound is returned for an unknown product.
	ErrProductNotFound errstr = "product not found"
	// ErrInvalidOrg is returned for an org ID that is empty or longer
	// than 64 characters.
	ErrInvalidOrg errstr = "invalid org"
	// ErrInvalidUser is returned for a user ID that is empty or longer
	// than 64 characters.
	ErrInvalidUser errstr = "invalid user"
	// ErrInvalidLimit is returned for a plan limit with an unknown scope,
	// window or unit, a count outside 1..MaxPeriodCount or negative
	// credits, or for more than MaxPlanLimits limits.
	ErrInvalidLimit errstr = "invalid limit"
	// ErrDuplicateLimit is returned for two limits of a plan with the same
	// scope and window.
	ErrDuplicateLimit errstr = "two limits have the same scope and window"
	// ErrInvalidPlan is returned for a plan name that is empty, longer
	// than 64 characters or not made of letters, digits, '.', '_' and '-'.
	ErrInvalidPlan errstr = "invalid plan name"
	// ErrPlanNotFound is returned for an unknown plan.
	ErrPlanNotFound errstr = "plan not found"
	// ErrPlanInUse is returned when deleting a plan an org or user is on,
	// or the product's default.
	ErrPlanInUse errstr = "plan is in use"
	// ErrInvalidCredits is returned for a grant of less than 1 credit.
	ErrInvalidCredits errstr = "credits must be positive"
	// ErrInvalidRequestID is returned for a grant request ID longer than
	// 32 characters.
	ErrInvalidRequestID errstr = "invalid request id"
	// ErrRequestConflict is returned when a grant's request ID was used
	// before.
	ErrRequestConflict errstr = "request id was used for another request"
	// ErrForbidden is returned when a product's API key names another
	// product, or one that does not exist: a key manages only its own.
	ErrForbidden errstr = "forbidden"
)

type (
	// Controller changes the admin's credit settings.
	Controller interface {
		// SetProductEnabled switches credit limiting on or off for a
		// product. While it is off nothing is charged or recorded.
		SetProductEnabled(ctx context.Context, rq *entity.SetProductEnabledRequest) (*entity.SetProductEnabledResponse, error)
		// ListPlans returns a product's plans.
		ListPlans(ctx context.Context, rq *entity.ListPlansRequest) (*entity.ListPlansResponse, error)
		// SavePlan creates a product's plan, or replaces its limits.
		SavePlan(ctx context.Context, rq *entity.SavePlanRequest) (*entity.SavePlanResponse, error)
		// DeletePlan deletes a product's plan that no org or user is on
		// and that is not its default.
		DeletePlan(ctx context.Context, rq *entity.DeletePlanRequest) (*entity.DeletePlanResponse, error)
		// AssignPlan puts an org, or one user of it, on a product's plan,
		// or takes it off its own plan.
		AssignPlan(ctx context.Context, rq *entity.AssignPlanRequest) (*entity.AssignPlanResponse, error)
		// CreateGrant gives a user a bucket of extra credits that expires
		// one month later, at the next 00:00 UTC, and records it in the
		// ledger.
		CreateGrant(ctx context.Context, rq *entity.CreateGrantRequest) (*entity.CreateGrantResponse, error)
		// SetProductDefaults sets a product's default plan, which applies
		// to the orgs the admin put on no plan.
		SetProductDefaults(ctx context.Context, rq *entity.SetProductDefaultsRequest) (*entity.SetProductDefaultsResponse, error)
		// ListProducts returns every product with its API keys and plans.
		ListProducts(ctx context.Context, rq *entity.ListProductsRequest) (*entity.ListProductsResponse, error)
		// ListOrgUsage returns a product's orgs with their plans and org
		// windows open now.
		ListOrgUsage(ctx context.Context, rq *entity.ListOrgUsageRequest) (*entity.ListOrgUsageResponse, error)
		// ListUserUsage returns up to MaxUsageUsers users of a product
		// with their plans, user windows open now and grants.
		ListUserUsage(ctx context.Context, rq *entity.ListUserUsageRequest) (*entity.ListUserUsageResponse, error)
	}

	// Params are the controller's dependencies.
	Params struct {
		Products repository.ProductRepository
		Credits  repository.CreditRepository
		Plans    repository.PlanRepository
		Usage    repository.UsageRepository
		IDGen    idgen.Service
		Now      func() time.Time
	}

	controller struct {
		products repository.ProductRepository
		credits  repository.CreditRepository
		plans    repository.PlanRepository
		usage    repository.UsageRepository
		ids      idgen.Service
		now      func() time.Time
	}
)

// New returns the credit admin controller.
func New(p Params) Controller {
	c := &controller{products: p.Products, credits: p.Credits, plans: p.Plans, usage: p.Usage, ids: p.IDGen, now: p.Now}
	if c.now == nil {
		c.now = time.Now
	}
	return c
}

func (c *controller) SetProductEnabled(ctx context.Context, rq *entity.SetProductEnabledRequest) (*entity.SetProductEnabledResponse, error) {
	s, err := c.products.SetProductEnabled(ctx, rq.ProductName, rq.Enabled)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("set product enabled: %w", err)
	}
	return &entity.SetProductEnabledResponse{Product: mappermodel.FromProductModelToProductEntity(s)}, nil
}

func (c *controller) ListPlans(ctx context.Context, rq *entity.ListPlansRequest) (*entity.ListPlansResponse, error) {
	s, err := c.findProduct(ctx, rq.CallerProductID, rq.ProductName)
	if err != nil {
		return nil, err
	}
	plans, err := c.plans.ListPlans(ctx, s.ID)
	if err != nil {
		return nil, fmt.Errorf("list plans: %w", err)
	}
	return &entity.ListPlansResponse{
		Product: mappermodel.FromProductModelToProductEntity(s),
		Plans:   mappermodel.FromPlanModelsToPlanEntities(plans),
	}, nil
}

func (c *controller) SavePlan(ctx context.Context, rq *entity.SavePlanRequest) (*entity.SavePlanResponse, error) {
	if !_planName.MatchString(rq.Name) {
		return nil, ErrInvalidPlan
	}
	if len(rq.Limits) > MaxPlanLimits {
		return nil, ErrInvalidLimit
	}
	type window struct {
		scope model.LimitScope
		typ   model.WindowType
		unit  model.PeriodUnit
		count int32
	}
	seen := make(map[window]bool, len(rq.Limits))
	limits := make([]model.PlanLimit, len(rq.Limits))
	for i, l := range rq.Limits {
		m := mappermodel.FromPlanLimitEntityToPlanLimitModel(l)
		if m.LimitScope == model.LimitScopeInvalid || m.WindowType == model.WindowTypeInvalid || m.PeriodUnit == model.PeriodUnitInvalid || m.PeriodCount < 1 || m.PeriodCount > MaxPeriodCount || m.Credits < 0 {
			return nil, ErrInvalidLimit
		}
		w := window{m.LimitScope, m.WindowType, m.PeriodUnit, m.PeriodCount}
		if seen[w] {
			return nil, ErrDuplicateLimit
		}
		seen[w] = true
		limits[i] = m
	}
	s, err := c.findProduct(ctx, rq.CallerProductID, rq.ProductName)
	if err != nil {
		return nil, err
	}
	now := c.now().UTC()
	p, err := c.plans.SavePlan(ctx, model.Plan{
		ID: c.ids.NextID(), CreatedAt: now, UpdatedAt: now, ProductID: s.ID, Name: rq.Name, Limits: limits,
	}, c.ids.NextID)
	if err != nil {
		return nil, fmt.Errorf("save plan: %w", err)
	}
	return &entity.SavePlanResponse{
		Product: mappermodel.FromProductModelToProductEntity(s),
		Plan:    mappermodel.FromPlanModelToPlanEntity(p),
	}, nil
}

func (c *controller) DeletePlan(ctx context.Context, rq *entity.DeletePlanRequest) (*entity.DeletePlanResponse, error) {
	s, err := c.findProduct(ctx, rq.CallerProductID, rq.ProductName)
	if err != nil {
		return nil, err
	}
	err = c.plans.DeletePlan(ctx, s.ID, rq.Name)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, ErrPlanNotFound
	case errors.Is(err, repository.ErrPlanInUse):
		return nil, ErrPlanInUse
	case err != nil:
		return nil, fmt.Errorf("delete plan: %w", err)
	}
	return &entity.DeletePlanResponse{}, nil
}

func (c *controller) AssignPlan(ctx context.Context, rq *entity.AssignPlanRequest) (*entity.AssignPlanResponse, error) {
	if !validSubject(rq.OrgID) {
		return nil, ErrInvalidOrg
	}
	if len(rq.UserID) > _maxSubjectLen {
		return nil, ErrInvalidUser
	}
	s, err := c.findProduct(ctx, rq.CallerProductID, rq.ProductName)
	if err != nil {
		return nil, err
	}
	err = c.plans.AssignPlan(ctx, s.ID, rq.OrgID, rq.UserID, rq.Plan, c.now().UTC(), c.ids.NextID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrPlanNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("assign plan: %w", err)
	}
	return &entity.AssignPlanResponse{
		Product: mappermodel.FromProductModelToProductEntity(s), OrgID: rq.OrgID, UserID: rq.UserID, Plan: rq.Plan,
	}, nil
}

func (c *controller) CreateGrant(ctx context.Context, rq *entity.CreateGrantRequest) (*entity.CreateGrantResponse, error) {
	if !validSubject(rq.OrgID) {
		return nil, ErrInvalidOrg
	}
	if !validSubject(rq.UserID) {
		return nil, ErrInvalidUser
	}
	if rq.Credits <= 0 {
		return nil, ErrInvalidCredits
	}
	if len(rq.RequestID) > _maxRequestIDLen {
		return nil, ErrInvalidRequestID
	}
	requestID := rq.RequestID
	if requestID == "" {
		requestID = rand.Text()
	}
	s, err := c.findProduct(ctx, rq.CallerProductID, rq.ProductName)
	if err != nil {
		return nil, err
	}
	now := c.now().UTC()
	b, e, err := c.credits.CreateGrant(ctx, model.CreditBucket{
		ID:         c.ids.NextID(),
		CreatedAt:  now,
		ProductID:  s.ID,
		OrgID:      rq.OrgID,
		UserID:     rq.UserID,
		BucketType: model.BucketTypeGrant,
		Amount:     rq.Credits,
		Remaining:  rq.Credits,
		ExpiresAt:  GrantExpiry(now),
	}, model.LedgerEntry{
		ID:        c.ids.NextID(),
		CreatedAt: now,
		ProductID: s.ID,
		OrgID:     rq.OrgID,
		UserID:    rq.UserID,
		EntryType: model.EntryTypeGrant,
		RequestID: &requestID,
		Amount:    rq.Credits,
		ActorType: grantActor(rq.CallerProductID),
	}, c.ids.NextID)
	if errors.Is(err, repository.ErrRequestConflict) {
		return nil, ErrRequestConflict
	}
	if err != nil {
		return nil, fmt.Errorf("create grant: %w", err)
	}
	return &entity.CreateGrantResponse{
		Product:     mappermodel.FromProductModelToProductEntity(s),
		Bucket:      mappermodel.FromCreditBucketModelToCreditBucketEntity(b),
		LedgerEntry: mappermodel.FromLedgerEntryModelToLedgerEntryEntity(e),
	}, nil
}

func (c *controller) SetProductDefaults(ctx context.Context, rq *entity.SetProductDefaultsRequest) (*entity.SetProductDefaultsResponse, error) {
	s, err := c.findProduct(ctx, rq.CallerProductID, rq.ProductName)
	if err != nil {
		return nil, err
	}
	s, err = c.plans.SetDefaultPlan(ctx, s.ID, rq.Plan)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrPlanNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("set default plan: %w", err)
	}
	return &entity.SetProductDefaultsResponse{Product: mappermodel.FromProductModelToProductEntity(s), Plan: rq.Plan}, nil
}

func (c *controller) ListProducts(ctx context.Context, _ *entity.ListProductsRequest) (*entity.ListProductsResponse, error) {
	products, err := c.products.ListProducts(ctx)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	keys, err := c.products.ListProductAPIKeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("list api keys: %w", err)
	}
	byProduct := make(map[int64][]entity.ProductAPIKey, len(products))
	for _, k := range keys {
		byProduct[k.ProductID] = append(byProduct[k.ProductID], mappermodel.FromProductAPIKeyModelToProductAPIKeyEntity(k))
	}
	rs := &entity.ListProductsResponse{Products: make([]entity.ProductWithKeys, 0, len(products))}
	for _, s := range products {
		plans, err := c.plans.ListPlans(ctx, s.ID)
		if err != nil {
			return nil, fmt.Errorf("list plans: %w", err)
		}
		rs.Products = append(rs.Products, entity.ProductWithKeys{
			Product: mappermodel.FromProductModelToProductEntity(s),
			APIKeys: byProduct[s.ID],
			Plans:   mappermodel.FromPlanModelsToPlanEntities(plans),
		})
	}
	return rs, nil
}

func (c *controller) ListOrgUsage(ctx context.Context, rq *entity.ListOrgUsageRequest) (*entity.ListOrgUsageResponse, error) {
	s, err := c.findProduct(ctx, 0, rq.ProductName)
	if err != nil {
		return nil, err
	}
	orgs, err := c.usage.ListOrgUsage(ctx, s, c.now().UTC())
	if err != nil {
		return nil, fmt.Errorf("list org usage: %w", err)
	}
	rs := &entity.ListOrgUsageResponse{Product: mappermodel.FromProductModelToProductEntity(s), Orgs: make([]entity.OrgUsage, 0, len(orgs))}
	for _, o := range orgs {
		rs.Orgs = append(rs.Orgs, entity.OrgUsage{OrgID: o.OrgID, Plan: planName(o.Plan), Custom: o.Custom, Windows: windowUsages(o.Windows)})
	}
	return rs, nil
}

func (c *controller) ListUserUsage(ctx context.Context, rq *entity.ListUserUsageRequest) (*entity.ListUserUsageResponse, error) {
	if rq.OrgID != "" && !validSubject(rq.OrgID) {
		return nil, ErrInvalidOrg
	}
	s, err := c.findProduct(ctx, 0, rq.ProductName)
	if err != nil {
		return nil, err
	}
	// One more than shown tells whether the list was cut short.
	users, err := c.usage.ListUserUsage(ctx, s, rq.OrgID, c.now().UTC(), MaxUsageUsers+1)
	if err != nil {
		return nil, fmt.Errorf("list user usage: %w", err)
	}
	rs := &entity.ListUserUsageResponse{Product: mappermodel.FromProductModelToProductEntity(s), Truncated: len(users) > MaxUsageUsers}
	users = users[:min(len(users), MaxUsageUsers)]
	rs.Users = make([]entity.UserUsage, 0, len(users))
	for _, u := range users {
		rs.Users = append(rs.Users, entity.UserUsage{
			OrgID: u.OrgID, UserID: u.UserID, Plan: planName(u.Plan), Custom: u.Custom, Windows: windowUsages(u.Windows), Grants: u.Grants,
		})
	}
	return rs, nil
}

// planName is p's name; "" for no plan.
func planName(p *model.Plan) string {
	if p == nil {
		return ""
	}
	return p.Name
}

// windowUsages maps limits with their windows to window usages.
func windowUsages(ws []repository.LimitWindow) []entity.WindowUsage {
	us := make([]entity.WindowUsage, len(ws))
	for i, w := range ws {
		us[i] = mappermodel.FromWindowUsageModelToWindowUsageEntity(w.Limit, w.Usage)
	}
	return us
}

// GrantExpiry is when a grant made at t expires: one month later, at the
// next 00:00 UTC. A day the next month lacks (the 31st) becomes its last
// day, so a grant made on Jan 31 expires on Mar 1 at 00:00 UTC.
func GrantExpiry(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	if last := time.Date(y, m+2, 0, 0, 0, 0, 0, time.UTC).Day(); d > last {
		d = last
	}
	return time.Date(y, m+1, d+1, 0, 0, 0, 0, time.UTC)
}

// findProduct returns the product named name. A product's key (caller not
// 0) gets ErrForbidden for any product but its own, unknown ones included,
// so it learns nothing about other products.
func (c *controller) findProduct(ctx context.Context, caller int64, name string) (model.Product, error) {
	s, err := c.products.FindProductByName(ctx, name)
	if caller != 0 && (errors.Is(err, repository.ErrNotFound) || (err == nil && s.ID != caller)) {
		return model.Product{}, ErrForbidden
	}
	if errors.Is(err, repository.ErrNotFound) {
		return model.Product{}, ErrProductNotFound
	}
	if err != nil {
		return model.Product{}, fmt.Errorf("find product: %w", err)
	}
	return s, nil
}

func validSubject(id string) bool {
	return id != "" && len(id) <= _maxSubjectLen
}

// grantActor is who a grant's ledger entry names: the calling product, or
// the root admin when caller is 0.
func grantActor(caller int64) model.ActorType {
	if caller != 0 {
		return model.ActorTypeProduct
	}
	return model.ActorTypeAdmin
}
