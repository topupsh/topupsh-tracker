// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

// Package creditadmin holds the admin's credit settings: the per-service
// switch, org and user limits, and grants.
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

// _maxSubjectLen is the longest org or user ID a service may use.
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

var (
	// ErrServiceNotFound is returned for an unknown service.
	ErrServiceNotFound = errors.New("service not found")
	// ErrInvalidOrg is returned for an org ID that is empty or longer
	// than 64 characters.
	ErrInvalidOrg = errors.New("invalid org")
	// ErrInvalidUser is returned for a user ID that is empty or longer
	// than 64 characters.
	ErrInvalidUser = errors.New("invalid user")
	// ErrInvalidLimit is returned for a plan limit with an unknown scope,
	// window or unit, a count outside 1..MaxPeriodCount or negative
	// credits, or for more than MaxPlanLimits limits.
	ErrInvalidLimit = errors.New("invalid limit")
	// ErrDuplicateLimit is returned for two limits of a plan with the same
	// scope and window.
	ErrDuplicateLimit = errors.New("two limits have the same scope and window")
	// ErrInvalidPlan is returned for a plan name that is empty, longer
	// than 64 characters or not made of letters, digits, '.', '_' and '-'.
	ErrInvalidPlan = errors.New("invalid plan name")
	// ErrPlanNotFound is returned for an unknown plan.
	ErrPlanNotFound = errors.New("plan not found")
	// ErrPlanInUse is returned when deleting a plan an org or user is on,
	// or the service's default.
	ErrPlanInUse = errors.New("plan is in use")
	// ErrInvalidCredits is returned for a grant of less than 1 credit.
	ErrInvalidCredits = errors.New("credits must be positive")
	// ErrInvalidRequestID is returned for a grant request ID longer than
	// 32 characters.
	ErrInvalidRequestID = errors.New("invalid request id")
	// ErrRequestConflict is returned when a grant's request ID was used
	// before.
	ErrRequestConflict = errors.New("request id was used for another request")
)

type (
	// Controller changes the admin's credit settings.
	Controller interface {
		// SetServiceEnabled switches credit limiting on or off for a
		// service. While it is off nothing is charged or recorded.
		SetServiceEnabled(ctx context.Context, rq *entity.SetServiceEnabledRequest) (*entity.SetServiceEnabledResponse, error)
		// ListPlans returns a service's plans.
		ListPlans(ctx context.Context, rq *entity.ListPlansRequest) (*entity.ListPlansResponse, error)
		// SavePlan creates a service's plan, or replaces its limits.
		SavePlan(ctx context.Context, rq *entity.SavePlanRequest) (*entity.SavePlanResponse, error)
		// DeletePlan deletes a service's plan that no org or user is on
		// and that is not its default.
		DeletePlan(ctx context.Context, rq *entity.DeletePlanRequest) (*entity.DeletePlanResponse, error)
		// AssignPlan puts an org, or one user of it, on a service's plan,
		// or takes it off its own plan.
		AssignPlan(ctx context.Context, rq *entity.AssignPlanRequest) (*entity.AssignPlanResponse, error)
		// CreateGrant gives a user a bucket of extra credits that expires
		// one month later, at the next 00:00 UTC, and records it in the
		// ledger.
		CreateGrant(ctx context.Context, rq *entity.CreateGrantRequest) (*entity.CreateGrantResponse, error)
		// SetServiceDefaults sets a service's default plan, which applies
		// to the orgs the admin put on no plan.
		SetServiceDefaults(ctx context.Context, rq *entity.SetServiceDefaultsRequest) (*entity.SetServiceDefaultsResponse, error)
		// ListServices returns every service with its API keys and plans.
		ListServices(ctx context.Context, rq *entity.ListServicesRequest) (*entity.ListServicesResponse, error)
		// ListOrgUsage returns a service's orgs with their plans and org
		// windows open now.
		ListOrgUsage(ctx context.Context, rq *entity.ListOrgUsageRequest) (*entity.ListOrgUsageResponse, error)
		// ListUserUsage returns up to MaxUsageUsers users of a service
		// with their plans, user windows open now and grants.
		ListUserUsage(ctx context.Context, rq *entity.ListUserUsageRequest) (*entity.ListUserUsageResponse, error)
	}

	// Params are the controller's dependencies.
	Params struct {
		Services repository.ServiceRepository
		Credits  repository.CreditRepository
		Plans    repository.PlanRepository
		Usage    repository.UsageRepository
		IDGen    idgen.Service
		Now      func() time.Time
	}

	controller struct {
		services repository.ServiceRepository
		credits  repository.CreditRepository
		plans    repository.PlanRepository
		usage    repository.UsageRepository
		ids      idgen.Service
		now      func() time.Time
	}
)

// New returns the credit admin controller.
func New(p Params) Controller {
	c := &controller{services: p.Services, credits: p.Credits, plans: p.Plans, usage: p.Usage, ids: p.IDGen, now: p.Now}
	if c.now == nil {
		c.now = time.Now
	}
	return c
}

func (c *controller) SetServiceEnabled(ctx context.Context, rq *entity.SetServiceEnabledRequest) (*entity.SetServiceEnabledResponse, error) {
	s, err := c.services.SetServiceEnabled(ctx, rq.ServiceName, rq.Enabled)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrServiceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("set service enabled: %w", err)
	}
	return &entity.SetServiceEnabledResponse{Service: mappermodel.FromServiceModelToServiceEntity(s)}, nil
}

func (c *controller) ListPlans(ctx context.Context, rq *entity.ListPlansRequest) (*entity.ListPlansResponse, error) {
	s, err := c.findService(ctx, rq.ServiceName)
	if err != nil {
		return nil, err
	}
	plans, err := c.plans.ListPlans(ctx, s.ID)
	if err != nil {
		return nil, fmt.Errorf("list plans: %w", err)
	}
	return &entity.ListPlansResponse{
		Service: mappermodel.FromServiceModelToServiceEntity(s),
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
	s, err := c.findService(ctx, rq.ServiceName)
	if err != nil {
		return nil, err
	}
	now := c.now().UTC()
	p, err := c.plans.SavePlan(ctx, model.Plan{
		ID: c.ids.NextID(), CreatedAt: now, UpdatedAt: now, ServiceID: s.ID, Name: rq.Name, Limits: limits,
	}, c.ids.NextID)
	if err != nil {
		return nil, fmt.Errorf("save plan: %w", err)
	}
	return &entity.SavePlanResponse{
		Service: mappermodel.FromServiceModelToServiceEntity(s),
		Plan:    mappermodel.FromPlanModelToPlanEntity(p),
	}, nil
}

func (c *controller) DeletePlan(ctx context.Context, rq *entity.DeletePlanRequest) (*entity.DeletePlanResponse, error) {
	s, err := c.findService(ctx, rq.ServiceName)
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
	s, err := c.findService(ctx, rq.ServiceName)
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
		Service: mappermodel.FromServiceModelToServiceEntity(s), OrgID: rq.OrgID, UserID: rq.UserID, Plan: rq.Plan,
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
	s, err := c.findService(ctx, rq.ServiceName)
	if err != nil {
		return nil, err
	}
	now := c.now().UTC()
	b, e, err := c.credits.CreateGrant(ctx, model.CreditBucket{
		ID:         c.ids.NextID(),
		CreatedAt:  now,
		ServiceID:  s.ID,
		OrgID:      rq.OrgID,
		UserID:     rq.UserID,
		BucketType: model.BucketTypeGrant,
		Amount:     rq.Credits,
		Remaining:  rq.Credits,
		ExpiresAt:  GrantExpiry(now),
	}, model.LedgerEntry{
		ID:        c.ids.NextID(),
		CreatedAt: now,
		ServiceID: s.ID,
		OrgID:     rq.OrgID,
		UserID:    rq.UserID,
		EntryType: model.EntryTypeGrant,
		RequestID: &requestID,
		Amount:    rq.Credits,
		ActorType: model.ActorTypeAdmin,
	}, c.ids.NextID)
	if errors.Is(err, repository.ErrRequestConflict) {
		return nil, ErrRequestConflict
	}
	if err != nil {
		return nil, fmt.Errorf("create grant: %w", err)
	}
	return &entity.CreateGrantResponse{
		Service:     mappermodel.FromServiceModelToServiceEntity(s),
		Bucket:      mappermodel.FromCreditBucketModelToCreditBucketEntity(b),
		LedgerEntry: mappermodel.FromLedgerEntryModelToLedgerEntryEntity(e),
	}, nil
}

func (c *controller) SetServiceDefaults(ctx context.Context, rq *entity.SetServiceDefaultsRequest) (*entity.SetServiceDefaultsResponse, error) {
	s, err := c.findService(ctx, rq.ServiceName)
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
	return &entity.SetServiceDefaultsResponse{Service: mappermodel.FromServiceModelToServiceEntity(s), Plan: rq.Plan}, nil
}

func (c *controller) ListServices(ctx context.Context, _ *entity.ListServicesRequest) (*entity.ListServicesResponse, error) {
	services, err := c.services.ListServices(ctx)
	if err != nil {
		return nil, fmt.Errorf("list services: %w", err)
	}
	keys, err := c.services.ListServiceAPIKeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("list api keys: %w", err)
	}
	byService := make(map[int64][]entity.ServiceAPIKey, len(services))
	for _, k := range keys {
		byService[k.ServiceID] = append(byService[k.ServiceID], mappermodel.FromServiceAPIKeyModelToServiceAPIKeyEntity(k))
	}
	rs := &entity.ListServicesResponse{Services: make([]entity.ServiceWithKeys, 0, len(services))}
	for _, s := range services {
		plans, err := c.plans.ListPlans(ctx, s.ID)
		if err != nil {
			return nil, fmt.Errorf("list plans: %w", err)
		}
		rs.Services = append(rs.Services, entity.ServiceWithKeys{
			Service: mappermodel.FromServiceModelToServiceEntity(s),
			APIKeys: byService[s.ID],
			Plans:   mappermodel.FromPlanModelsToPlanEntities(plans),
		})
	}
	return rs, nil
}

func (c *controller) ListOrgUsage(ctx context.Context, rq *entity.ListOrgUsageRequest) (*entity.ListOrgUsageResponse, error) {
	s, err := c.findService(ctx, rq.ServiceName)
	if err != nil {
		return nil, err
	}
	orgs, err := c.usage.ListOrgUsage(ctx, s, c.now().UTC())
	if err != nil {
		return nil, fmt.Errorf("list org usage: %w", err)
	}
	rs := &entity.ListOrgUsageResponse{Service: mappermodel.FromServiceModelToServiceEntity(s), Orgs: make([]entity.OrgUsage, 0, len(orgs))}
	for _, o := range orgs {
		rs.Orgs = append(rs.Orgs, entity.OrgUsage{OrgID: o.OrgID, Plan: planName(o.Plan), Custom: o.Custom, Windows: windowUsages(o.Windows)})
	}
	return rs, nil
}

func (c *controller) ListUserUsage(ctx context.Context, rq *entity.ListUserUsageRequest) (*entity.ListUserUsageResponse, error) {
	if rq.OrgID != "" && !validSubject(rq.OrgID) {
		return nil, ErrInvalidOrg
	}
	s, err := c.findService(ctx, rq.ServiceName)
	if err != nil {
		return nil, err
	}
	// One more than shown tells whether the list was cut short.
	users, err := c.usage.ListUserUsage(ctx, s, rq.OrgID, c.now().UTC(), MaxUsageUsers+1)
	if err != nil {
		return nil, fmt.Errorf("list user usage: %w", err)
	}
	rs := &entity.ListUserUsageResponse{Service: mappermodel.FromServiceModelToServiceEntity(s), Truncated: len(users) > MaxUsageUsers}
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

func (c *controller) findService(ctx context.Context, name string) (model.Service, error) {
	s, err := c.services.FindServiceByName(ctx, name)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Service{}, ErrServiceNotFound
	}
	if err != nil {
		return model.Service{}, fmt.Errorf("find service: %w", err)
	}
	return s, nil
}

func validSubject(id string) bool {
	return id != "" && len(id) <= _maxSubjectLen
}
