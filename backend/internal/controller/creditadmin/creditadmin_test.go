// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package creditadmin

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
	"github.com/topupsh/topupsh-tracker/backend/internal/repository"
	repomocks "github.com/topupsh/topupsh-tracker/backend/internal/repository/mocks"
	idgenmocks "github.com/topupsh/topupsh-tracker/backend/internal/service/idgen/mocks"
)

var (
	_now    = time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	errBoom = errors.New("boom")
	_mesher = model.Service{ID: 7, Name: "mesher", Enabled: true}
)

type deps struct {
	services *repomocks.MockServiceRepository
	credits  *repomocks.MockCreditRepository
	plans    *repomocks.MockPlanRepository
	usage    *repomocks.MockUsageRepository
	ids      *idgenmocks.MockService
}

func newController(t *testing.T) (Controller, deps) {
	t.Helper()
	ctrl := gomock.NewController(t)
	d := deps{
		services: repomocks.NewMockServiceRepository(ctrl),
		credits:  repomocks.NewMockCreditRepository(ctrl),
		plans:    repomocks.NewMockPlanRepository(ctrl),
		usage:    repomocks.NewMockUsageRepository(ctrl),
		ids:      idgenmocks.NewMockService(ctrl),
	}
	c := New(Params{
		Services: d.services,
		Credits:  d.credits,
		Plans:    d.plans,
		Usage:    d.usage,
		IDGen:    d.ids,
		Now:      func() time.Time { return _now },
	})
	return c, d
}

func ptr(v int64) *int64 { return &v }

func TestNew_Defaults(t *testing.T) {
	c := New(Params{}).(*controller)
	assert.WithinDuration(t, time.Now(), c.now(), time.Second)
}

func TestSetServiceEnabled(t *testing.T) {
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().SetServiceEnabled(ctx, "mesher", true).Return(_mesher, nil)
		rs, err := c.SetServiceEnabled(ctx, &entity.SetServiceEnabledRequest{ServiceName: "mesher", Enabled: true})
		require.NoError(t, err)
		assert.Equal(t, entity.Service{ID: 7, Name: "mesher", Enabled: true}, rs.Service)
	})
	t.Run("not found", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().SetServiceEnabled(ctx, "nope", false).Return(model.Service{}, repository.ErrNotFound)
		_, err := c.SetServiceEnabled(ctx, &entity.SetServiceEnabledRequest{ServiceName: "nope"})
		assert.ErrorIs(t, err, ErrServiceNotFound)
	})
	t.Run("db error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().SetServiceEnabled(ctx, "mesher", false).Return(model.Service{}, errBoom)
		_, err := c.SetServiceEnabled(ctx, &entity.SetServiceEnabledRequest{ServiceName: "mesher"})
		assert.ErrorIs(t, err, errBoom)
	})
}

// _pro is mesher's plan pro: 10 per 5h session and 100 a week per user.
var _pro = model.Plan{ID: 3, ServiceID: 7, Name: "pro", Limits: []model.PlanLimit{
	{LimitScope: model.LimitScopeUser, WindowType: model.WindowTypeSession, PeriodUnit: model.PeriodUnitHour, PeriodCount: 5, Credits: 10},
	{LimitScope: model.LimitScopeUser, WindowType: model.WindowTypeFixed, PeriodUnit: model.PeriodUnitWeek, PeriodCount: 1, Credits: 100},
}}

var _proLimits = []entity.PlanLimit{
	{Scope: "user", Window: "session", Unit: "hour", Count: 5, Credits: 10},
	{Scope: "user", Window: "fixed", Unit: "week", Count: 1, Credits: 100},
}

func TestListPlans(t *testing.T) {
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.plans.EXPECT().ListPlans(ctx, int64(7)).Return([]model.Plan{_pro}, nil)
		rs, err := c.ListPlans(ctx, &entity.ListPlansRequest{ServiceName: "mesher"})
		require.NoError(t, err)
		assert.Equal(t, "mesher", rs.Service.Name)
		assert.Equal(t, []entity.Plan{{ID: 3, ServiceID: 7, Name: "pro", Limits: _proLimits}}, rs.Plans)
	})
	t.Run("service not found", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "nope").Return(model.Service{}, repository.ErrNotFound)
		_, err := c.ListPlans(ctx, &entity.ListPlansRequest{ServiceName: "nope"})
		assert.ErrorIs(t, err, ErrServiceNotFound)
	})
	t.Run("find service error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(model.Service{}, errBoom)
		_, err := c.ListPlans(ctx, &entity.ListPlansRequest{ServiceName: "mesher"})
		assert.ErrorIs(t, err, errBoom)
	})
	t.Run("db error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.plans.EXPECT().ListPlans(ctx, int64(7)).Return(nil, errBoom)
		_, err := c.ListPlans(ctx, &entity.ListPlansRequest{ServiceName: "mesher"})
		assert.ErrorIs(t, err, errBoom)
	})
}

func TestSavePlan(t *testing.T) {
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.ids.EXPECT().NextID().Return(int64(3))
		want := _pro
		want.CreatedAt, want.UpdatedAt = _now, _now
		d.plans.EXPECT().SavePlan(ctx, want, gomock.Any()).Return(_pro, nil)
		rs, err := c.SavePlan(ctx, &entity.SavePlanRequest{ServiceName: "mesher", Name: "pro", Limits: _proLimits})
		require.NoError(t, err)
		assert.Equal(t, entity.Plan{ID: 3, ServiceID: 7, Name: "pro", Limits: _proLimits}, rs.Plan)
		assert.Equal(t, "mesher", rs.Service.Name)
	})
	t.Run("invalid", func(t *testing.T) {
		c, _ := newController(t)
		ok := _proLimits[0]
		with := func(f func(l *entity.PlanLimit)) []entity.PlanLimit {
			l := ok
			f(&l)
			return []entity.PlanLimit{l}
		}
		for name, tc := range map[string]struct {
			plan   string
			limits []entity.PlanLimit
			want   error
		}{
			"empty name":      {"", nil, ErrInvalidPlan},
			"long name":       {strings.Repeat("p", 65), nil, ErrInvalidPlan},
			"name with slash": {"a/b", nil, ErrInvalidPlan},
			"too many limits": {"pro", make([]entity.PlanLimit, MaxPlanLimits+1), ErrInvalidLimit},
			"unknown scope":   {"pro", with(func(l *entity.PlanLimit) { l.Scope = "team" }), ErrInvalidLimit},
			"unknown window":  {"pro", with(func(l *entity.PlanLimit) { l.Window = "rolling" }), ErrInvalidLimit},
			"unknown unit":    {"pro", with(func(l *entity.PlanLimit) { l.Unit = "year" }), ErrInvalidLimit},
			"zero count":      {"pro", with(func(l *entity.PlanLimit) { l.Count = 0 }), ErrInvalidLimit},
			"huge count":      {"pro", with(func(l *entity.PlanLimit) { l.Count = MaxPeriodCount + 1 }), ErrInvalidLimit},
			"negative":        {"pro", with(func(l *entity.PlanLimit) { l.Credits = -1 }), ErrInvalidLimit},
			"duplicate":       {"pro", []entity.PlanLimit{ok, ok}, ErrDuplicateLimit},
		} {
			_, err := c.SavePlan(ctx, &entity.SavePlanRequest{ServiceName: "mesher", Name: tc.plan, Limits: tc.limits})
			assert.ErrorIs(t, err, tc.want, name)
		}
	})
	t.Run("service not found", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "nope").Return(model.Service{}, repository.ErrNotFound)
		_, err := c.SavePlan(ctx, &entity.SavePlanRequest{ServiceName: "nope", Name: "pro"})
		assert.ErrorIs(t, err, ErrServiceNotFound)
	})
	t.Run("db error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.ids.EXPECT().NextID().Return(int64(3))
		d.plans.EXPECT().SavePlan(ctx, gomock.Any(), gomock.Any()).Return(model.Plan{}, errBoom)
		_, err := c.SavePlan(ctx, &entity.SavePlanRequest{ServiceName: "mesher", Name: "pro"})
		assert.ErrorIs(t, err, errBoom)
	})
}

func TestDeletePlan(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		repoErr, want error
	}{
		"ok":        {nil, nil},
		"not found": {repository.ErrNotFound, ErrPlanNotFound},
		"in use":    {repository.ErrPlanInUse, ErrPlanInUse},
		"db error":  {errBoom, errBoom},
	} {
		t.Run(name, func(t *testing.T) {
			c, d := newController(t)
			d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
			d.plans.EXPECT().DeletePlan(ctx, int64(7), "pro").Return(tc.repoErr)
			rs, err := c.DeletePlan(ctx, &entity.DeletePlanRequest{ServiceName: "mesher", Name: "pro"})
			if tc.want == nil {
				require.NoError(t, err)
				assert.NotNil(t, rs)
				return
			}
			assert.ErrorIs(t, err, tc.want)
		})
	}
	t.Run("service not found", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "nope").Return(model.Service{}, repository.ErrNotFound)
		_, err := c.DeletePlan(ctx, &entity.DeletePlanRequest{ServiceName: "nope", Name: "pro"})
		assert.ErrorIs(t, err, ErrServiceNotFound)
	})
}

func TestAssignPlan(t *testing.T) {
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.plans.EXPECT().AssignPlan(ctx, int64(7), "o1", "u1", "pro", _now, gomock.Any()).Return(nil)
		rs, err := c.AssignPlan(ctx, &entity.AssignPlanRequest{ServiceName: "mesher", OrgID: "o1", UserID: "u1", Plan: "pro"})
		require.NoError(t, err)
		assert.Equal(t, entity.AssignPlanResponse{Service: entity.Service{ID: 7, Name: "mesher", Enabled: true}, OrgID: "o1", UserID: "u1", Plan: "pro"}, *rs)
	})
	t.Run("invalid", func(t *testing.T) {
		c, _ := newController(t)
		_, err := c.AssignPlan(ctx, &entity.AssignPlanRequest{ServiceName: "mesher"})
		assert.ErrorIs(t, err, ErrInvalidOrg)
		_, err = c.AssignPlan(ctx, &entity.AssignPlanRequest{ServiceName: "mesher", OrgID: "o1", UserID: strings.Repeat("u", 65)})
		assert.ErrorIs(t, err, ErrInvalidUser)
	})
	t.Run("service not found", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "nope").Return(model.Service{}, repository.ErrNotFound)
		_, err := c.AssignPlan(ctx, &entity.AssignPlanRequest{ServiceName: "nope", OrgID: "o1"})
		assert.ErrorIs(t, err, ErrServiceNotFound)
	})
	t.Run("plan not found", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.plans.EXPECT().AssignPlan(ctx, int64(7), "o1", "", "nope", _now, gomock.Any()).Return(repository.ErrNotFound)
		_, err := c.AssignPlan(ctx, &entity.AssignPlanRequest{ServiceName: "mesher", OrgID: "o1", Plan: "nope"})
		assert.ErrorIs(t, err, ErrPlanNotFound)
	})
	t.Run("db error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.plans.EXPECT().AssignPlan(ctx, int64(7), "o1", "", "", _now, gomock.Any()).Return(errBoom)
		_, err := c.AssignPlan(ctx, &entity.AssignPlanRequest{ServiceName: "mesher", OrgID: "o1"})
		assert.ErrorIs(t, err, errBoom)
	})
}

func TestCreateGrant(t *testing.T) {
	ctx := context.Background()
	rq := &entity.CreateGrantRequest{RequestID: "g1", ServiceName: "mesher", OrgID: "o1", UserID: "u1", Credits: 100}
	g1 := "g1"
	expires := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	t.Run("ok", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		gomock.InOrder(
			d.ids.EXPECT().NextID().Return(int64(1)),
			d.ids.EXPECT().NextID().Return(int64(2)),
		)
		b := model.CreditBucket{
			ID: 1, CreatedAt: _now, ServiceID: 7, OrgID: "o1", UserID: "u1",
			BucketType: model.BucketTypeGrant, Amount: 100, Remaining: 100, ExpiresAt: expires,
		}
		e := model.LedgerEntry{
			ID: 2, CreatedAt: _now, ServiceID: 7, OrgID: "o1", UserID: "u1",
			EntryType: model.EntryTypeGrant, RequestID: &g1, Amount: 100, ActorType: model.ActorTypeAdmin,
		}
		saved := e
		saved.BalanceAfter = 150
		d.credits.EXPECT().CreateGrant(ctx, b, e, gomock.Any()).Return(b, saved, nil)
		rs, err := c.CreateGrant(ctx, rq)
		require.NoError(t, err)
		assert.Equal(t, "mesher", rs.Service.Name)
		assert.Equal(t, entity.BucketKindGrant, rs.Bucket.Kind)
		assert.Equal(t, expires, rs.Bucket.ExpiresAt)
		assert.Equal(t, entity.LedgerKindGrant, rs.LedgerEntry.Kind)
		assert.Equal(t, int64(150), rs.LedgerEntry.BalanceAfter)
		assert.Equal(t, "g1", rs.LedgerEntry.RequestID)
	})
	t.Run("request id made when missing", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.ids.EXPECT().NextID().Return(int64(1)).Times(2)
		d.credits.EXPECT().CreateGrant(ctx, gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, b model.CreditBucket, e model.LedgerEntry, _ func() int64) (model.CreditBucket, model.LedgerEntry, error) {
				return b, e, nil
			})
		norq := *rq
		norq.RequestID = ""
		rs, err := c.CreateGrant(ctx, &norq)
		require.NoError(t, err)
		assert.Len(t, rs.LedgerEntry.RequestID, 26)
	})
	t.Run("request conflict", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.ids.EXPECT().NextID().Return(int64(1)).Times(2)
		d.credits.EXPECT().CreateGrant(ctx, gomock.Any(), gomock.Any(), gomock.Any()).Return(model.CreditBucket{}, model.LedgerEntry{}, repository.ErrRequestConflict)
		_, err := c.CreateGrant(ctx, rq)
		assert.ErrorIs(t, err, ErrRequestConflict)
	})
	t.Run("invalid", func(t *testing.T) {
		c, _ := newController(t)
		for _, tc := range []struct {
			rq  entity.CreateGrantRequest
			err error
		}{
			{entity.CreateGrantRequest{ServiceName: "mesher", UserID: "u1", Credits: 1}, ErrInvalidOrg},
			{entity.CreateGrantRequest{ServiceName: "mesher", OrgID: "o1", Credits: 1}, ErrInvalidUser},
			{entity.CreateGrantRequest{ServiceName: "mesher", OrgID: "o1", UserID: strings.Repeat("u", 65), Credits: 1}, ErrInvalidUser},
			{entity.CreateGrantRequest{ServiceName: "mesher", OrgID: "o1", UserID: "u1"}, ErrInvalidCredits},
			{entity.CreateGrantRequest{ServiceName: "mesher", OrgID: "o1", UserID: "u1", Credits: -5}, ErrInvalidCredits},
			{entity.CreateGrantRequest{RequestID: strings.Repeat("g", 33), ServiceName: "mesher", OrgID: "o1", UserID: "u1", Credits: 1}, ErrInvalidRequestID},
		} {
			_, err := c.CreateGrant(ctx, &tc.rq)
			assert.ErrorIs(t, err, tc.err)
		}
	})
	t.Run("service not found", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(model.Service{}, repository.ErrNotFound)
		_, err := c.CreateGrant(ctx, rq)
		assert.ErrorIs(t, err, ErrServiceNotFound)
	})
	t.Run("create error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.ids.EXPECT().NextID().Return(int64(1)).Times(2)
		d.credits.EXPECT().CreateGrant(ctx, gomock.Any(), gomock.Any(), gomock.Any()).Return(model.CreditBucket{}, model.LedgerEntry{}, errBoom)
		_, err := c.CreateGrant(ctx, rq)
		assert.ErrorIs(t, err, errBoom)
	})
}

func TestGrantExpiry(t *testing.T) {
	for _, tc := range []struct{ at, want string }{
		{"2026-11-21T12:00:00Z", "2026-12-22T00:00:00Z"},
		{"2026-11-21T00:00:00Z", "2026-12-22T00:00:00Z"},
		{"2026-12-15T23:59:59Z", "2027-01-16T00:00:00Z"},
		{"2026-01-31T08:00:00Z", "2026-03-01T00:00:00Z"},
		{"2028-01-31T08:00:00Z", "2028-03-01T00:00:00Z"},
		{"2026-03-31T08:00:00Z", "2026-05-01T00:00:00Z"},
		{"2026-11-21T23:30:00-05:00", "2026-12-23T00:00:00Z"},
	} {
		at, err := time.Parse(time.RFC3339, tc.at)
		require.NoError(t, err)
		assert.Equal(t, tc.want, GrantExpiry(at).Format(time.RFC3339), tc.at)
	}
}

func TestSetServiceDefaults(t *testing.T) {
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		c, d := newController(t)
		saved := _mesher
		saved.DefaultPlanID = ptr(3)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.plans.EXPECT().SetDefaultPlan(ctx, int64(7), "pro").Return(saved, nil)
		rs, err := c.SetServiceDefaults(ctx, &entity.SetServiceDefaultsRequest{ServiceName: "mesher", Plan: "pro"})
		require.NoError(t, err)
		assert.Equal(t, entity.Service{ID: 7, Name: "mesher", Enabled: true, DefaultPlanID: ptr(3)}, rs.Service)
		assert.Equal(t, "pro", rs.Plan)
	})
	t.Run("service not found", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "nope").Return(model.Service{}, repository.ErrNotFound)
		_, err := c.SetServiceDefaults(ctx, &entity.SetServiceDefaultsRequest{ServiceName: "nope"})
		assert.ErrorIs(t, err, ErrServiceNotFound)
	})
	t.Run("plan not found", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.plans.EXPECT().SetDefaultPlan(ctx, int64(7), "nope").Return(model.Service{}, repository.ErrNotFound)
		_, err := c.SetServiceDefaults(ctx, &entity.SetServiceDefaultsRequest{ServiceName: "mesher", Plan: "nope"})
		assert.ErrorIs(t, err, ErrPlanNotFound)
	})
	t.Run("db error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.plans.EXPECT().SetDefaultPlan(ctx, int64(7), "").Return(model.Service{}, errBoom)
		_, err := c.SetServiceDefaults(ctx, &entity.SetServiceDefaultsRequest{ServiceName: "mesher"})
		assert.ErrorIs(t, err, errBoom)
	})
}

func TestListServices(t *testing.T) {
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		c, d := newController(t)
		tmphost := model.Service{ID: 8, Name: "tmphost"}
		d.services.EXPECT().ListServices(ctx).Return([]model.Service{_mesher, tmphost}, nil)
		d.services.EXPECT().ListServiceAPIKeys(ctx).Return([]model.ServiceAPIKey{
			{ID: 2, ServiceID: 7, Prefix: "tpk_b"},
			{ID: 1, ServiceID: 7, Prefix: "tpk_a", RevokedAt: &_now},
		}, nil)
		d.plans.EXPECT().ListPlans(ctx, int64(7)).Return([]model.Plan{_pro}, nil)
		d.plans.EXPECT().ListPlans(ctx, int64(8)).Return(nil, nil)
		rs, err := c.ListServices(ctx, &entity.ListServicesRequest{})
		require.NoError(t, err)
		require.Len(t, rs.Services, 2)
		assert.Equal(t, "mesher", rs.Services[0].Service.Name)
		assert.Equal(t, []entity.ServiceAPIKey{
			{ID: 2, ServiceID: 7, Prefix: "tpk_b"},
			{ID: 1, ServiceID: 7, Prefix: "tpk_a", RevokedAt: &_now},
		}, rs.Services[0].APIKeys)
		assert.Equal(t, []entity.Plan{{ID: 3, ServiceID: 7, Name: "pro", Limits: _proLimits}}, rs.Services[0].Plans)
		assert.Equal(t, "tmphost", rs.Services[1].Service.Name)
		assert.Empty(t, rs.Services[1].APIKeys)
		assert.Empty(t, rs.Services[1].Plans)
	})
	t.Run("list plans error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().ListServices(ctx).Return([]model.Service{_mesher}, nil)
		d.services.EXPECT().ListServiceAPIKeys(ctx).Return(nil, nil)
		d.plans.EXPECT().ListPlans(ctx, int64(7)).Return(nil, errBoom)
		_, err := c.ListServices(ctx, &entity.ListServicesRequest{})
		assert.ErrorIs(t, err, errBoom)
	})
	t.Run("list services error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().ListServices(ctx).Return(nil, errBoom)
		_, err := c.ListServices(ctx, &entity.ListServicesRequest{})
		assert.ErrorIs(t, err, errBoom)
	})
	t.Run("list keys error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().ListServices(ctx).Return(nil, nil)
		d.services.EXPECT().ListServiceAPIKeys(ctx).Return(nil, errBoom)
		_, err := c.ListServices(ctx, &entity.ListServicesRequest{})
		assert.ErrorIs(t, err, errBoom)
	})
}

func TestListOrgUsage(t *testing.T) {
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		month := model.PlanLimit{LimitScope: model.LimitScopeOrg, WindowType: model.WindowTypeFixed, PeriodUnit: model.PeriodUnitMonth, PeriodCount: 1, Credits: 100}
		start, end := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		team := model.Plan{Name: "team", Limits: []model.PlanLimit{month}}
		d.usage.EXPECT().ListOrgUsage(ctx, _mesher, _now).Return([]repository.OrgUsage{
			{OrgID: "o1", Plan: &team, Custom: true, Windows: []repository.LimitWindow{{Limit: month, Usage: model.WindowUsage{Used: 7, StartedAt: start, ResetsAt: end}}}},
			{OrgID: "o2"},
		}, nil)
		rs, err := c.ListOrgUsage(ctx, &entity.ListOrgUsageRequest{ServiceName: "mesher"})
		require.NoError(t, err)
		assert.Equal(t, "mesher", rs.Service.Name)
		assert.Equal(t, []entity.OrgUsage{
			{OrgID: "o1", Plan: "team", Custom: true, Windows: []entity.WindowUsage{{
				Limit: entity.PlanLimit{Scope: "org", Window: "fixed", Unit: "month", Count: 1, Credits: 100}, Used: 7, Remaining: 93, StartedAt: &start, ResetsAt: &end,
			}}},
			{OrgID: "o2", Windows: []entity.WindowUsage{}},
		}, rs.Orgs)
	})
	t.Run("service not found", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "nope").Return(model.Service{}, repository.ErrNotFound)
		_, err := c.ListOrgUsage(ctx, &entity.ListOrgUsageRequest{ServiceName: "nope"})
		assert.ErrorIs(t, err, ErrServiceNotFound)
	})
	t.Run("db error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.usage.EXPECT().ListOrgUsage(ctx, _mesher, _now).Return(nil, errBoom)
		_, err := c.ListOrgUsage(ctx, &entity.ListOrgUsageRequest{ServiceName: "mesher"})
		assert.ErrorIs(t, err, errBoom)
	})
}

func TestListUserUsage(t *testing.T) {
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.usage.EXPECT().ListUserUsage(ctx, _mesher, "o1", _now, MaxUsageUsers+1).Return([]repository.UserUsage{
			{OrgID: "o1", UserID: "u1", Plan: &_pro, Custom: true, Windows: []repository.LimitWindow{{Limit: _pro.Limits[0]}}, Grants: 5},
			{OrgID: "o1", UserID: "u2"},
		}, nil)
		rs, err := c.ListUserUsage(ctx, &entity.ListUserUsageRequest{ServiceName: "mesher", OrgID: "o1"})
		require.NoError(t, err)
		assert.False(t, rs.Truncated)
		assert.Equal(t, []entity.UserUsage{
			{OrgID: "o1", UserID: "u1", Plan: "pro", Custom: true, Windows: []entity.WindowUsage{{Limit: _proLimits[0], Remaining: 10}}, Grants: 5},
			{OrgID: "o1", UserID: "u2", Windows: []entity.WindowUsage{}},
		}, rs.Users)
	})
	t.Run("truncated", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.usage.EXPECT().ListUserUsage(ctx, _mesher, "", _now, MaxUsageUsers+1).Return(make([]repository.UserUsage, MaxUsageUsers+1), nil)
		rs, err := c.ListUserUsage(ctx, &entity.ListUserUsageRequest{ServiceName: "mesher"})
		require.NoError(t, err)
		assert.True(t, rs.Truncated)
		assert.Len(t, rs.Users, MaxUsageUsers)
	})
	t.Run("invalid org", func(t *testing.T) {
		c, _ := newController(t)
		_, err := c.ListUserUsage(ctx, &entity.ListUserUsageRequest{ServiceName: "mesher", OrgID: strings.Repeat("o", 65)})
		assert.ErrorIs(t, err, ErrInvalidOrg)
	})
	t.Run("service not found", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "nope").Return(model.Service{}, repository.ErrNotFound)
		_, err := c.ListUserUsage(ctx, &entity.ListUserUsageRequest{ServiceName: "nope"})
		assert.ErrorIs(t, err, ErrServiceNotFound)
	})
	t.Run("db error", func(t *testing.T) {
		c, d := newController(t)
		d.services.EXPECT().FindServiceByName(ctx, "mesher").Return(_mesher, nil)
		d.usage.EXPECT().ListUserUsage(ctx, _mesher, "", _now, MaxUsageUsers+1).Return(nil, errBoom)
		_, err := c.ListUserUsage(ctx, &entity.ListUserUsageRequest{ServiceName: "mesher"})
		assert.ErrorIs(t, err, errBoom)
	})
}
