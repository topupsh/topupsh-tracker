// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

func TestServiceMappers(t *testing.T) {
	now := time.Now()
	plan := int64(7)
	m := model.Service{ID: 1, Name: "mesher", Enabled: true, CreatedAt: now, DefaultPlanID: &plan}
	e := entity.Service{ID: 1, Name: "mesher", Enabled: true, CreatedAt: now, DefaultPlanID: &plan}
	assert.Equal(t, e, FromServiceModelToServiceEntity(m))
	assert.Equal(t, m, FromServiceEntityToServiceModel(e))
}

func TestServiceAPIKeyMappers(t *testing.T) {
	now := time.Now()
	m := model.ServiceAPIKey{ID: 2, ServiceID: 1, Prefix: "tpk_ab", KeyHash: "h", CreatedAt: now, RevokedAt: &now}
	e := entity.ServiceAPIKey{ID: 2, ServiceID: 1, Prefix: "tpk_ab", KeyHash: "h", CreatedAt: now, RevokedAt: &now}
	assert.Equal(t, e, FromServiceAPIKeyModelToServiceAPIKeyEntity(m))
	assert.Equal(t, m, FromServiceAPIKeyEntityToServiceAPIKeyModel(e))
}

func TestPlanMappers(t *testing.T) {
	now := time.Now()
	m := model.Plan{ID: 3, ServiceID: 1, Name: "pro", CreatedAt: now, UpdatedAt: now, Limits: []model.PlanLimit{
		{LimitScope: model.LimitScopeUser, WindowType: model.WindowTypeSession, PeriodUnit: model.PeriodUnitHour, PeriodCount: 5, Credits: 10},
		{LimitScope: model.LimitScopeOrg, WindowType: model.WindowTypeFixed, PeriodUnit: model.PeriodUnitWeek, PeriodCount: 1, Credits: 0},
	}}
	e := entity.Plan{ID: 3, ServiceID: 1, Name: "pro", CreatedAt: now, UpdatedAt: now, Limits: []entity.PlanLimit{
		{Scope: "user", Window: "session", Unit: "hour", Count: 5, Credits: 10},
		{Scope: "org", Window: "fixed", Unit: "week", Count: 1, Credits: 0},
	}}
	assert.Equal(t, e, FromPlanModelToPlanEntity(m))
	assert.Equal(t, m, FromPlanEntityToPlanModel(e))
	assert.Equal(t, []entity.Plan{e}, FromPlanModelsToPlanEntities([]model.Plan{m}))
	assert.Empty(t, FromPlanModelsToPlanEntities(nil))
	assert.Equal(t, model.PlanLimit{PeriodCount: 1}, FromPlanLimitEntityToPlanLimitModel(entity.PlanLimit{Scope: "x", Window: "y", Unit: "z", Count: 1}), "unknown kinds are 0")

	for typ, unit := range map[model.PeriodUnit]entity.PeriodUnit{model.PeriodUnitHour: "hour", model.PeriodUnitDay: "day", model.PeriodUnitWeek: "week", model.PeriodUnitMonth: "month"} {
		assert.Equal(t, unit, FromPlanLimitModelToPlanLimitEntity(model.PlanLimit{PeriodUnit: typ}).Unit)
		assert.Equal(t, typ, FromPlanLimitEntityToPlanLimitModel(entity.PlanLimit{Unit: unit}).PeriodUnit)
	}
}

func TestWindowUsageMappers(t *testing.T) {
	l := model.PlanLimit{LimitScope: model.LimitScopeUser, WindowType: model.WindowTypeSession, PeriodUnit: model.PeriodUnitHour, PeriodCount: 5, Credits: 10}
	start := time.Date(2026, 11, 30, 5, 0, 0, 0, time.FixedZone("x", 3600))
	end := start.Add(5 * time.Hour)
	startUTC, endUTC := start.UTC(), end.UTC()
	limit := entity.PlanLimit{Scope: "user", Window: "session", Unit: "hour", Count: 5, Credits: 10}
	assert.Equal(t, entity.WindowUsage{Limit: limit, Used: 4, Remaining: 6, StartedAt: &startUTC, ResetsAt: &endUTC},
		FromWindowUsageModelToWindowUsageEntity(l, model.WindowUsage{Used: 4, StartedAt: start, ResetsAt: end}))
	assert.Equal(t, entity.WindowUsage{Limit: limit, Remaining: 10}, FromWindowUsageModelToWindowUsageEntity(l, model.WindowUsage{}), "a session that has not started")
	assert.Equal(t, int64(0), FromWindowUsageModelToWindowUsageEntity(l, model.WindowUsage{Used: 12}).Remaining, "never below 0")
}

func TestCreditBucketMappers(t *testing.T) {
	now := time.Now()
	later := now.Add(time.Hour)
	m := model.CreditBucket{ID: 4, ServiceID: 1, OrgID: "o", UserID: "u", BucketType: model.BucketTypeGrant, Amount: 10, Remaining: 7, CreatedAt: now, ExpiresAt: later}
	e := entity.CreditBucket{ID: 4, ServiceID: 1, OrgID: "o", UserID: "u", Kind: entity.BucketKindGrant, Amount: 10, Remaining: 7, CreatedAt: now, ExpiresAt: later}
	assert.Equal(t, e, FromCreditBucketModelToCreditBucketEntity(m))
	assert.Equal(t, m, FromCreditBucketEntityToCreditBucketModel(e))
}

func TestChargeMappers(t *testing.T) {
	now := time.Now()
	r, x := "r", "x"
	four, six := int64(4), int64(6)
	spend := model.LedgerEntry{ID: 5, ServiceID: 1, RequestID: &x, OrgID: "o", UserID: "u", EntryType: model.EntryTypeSpend, Amount: -2, BalanceAfter: 3, AvailableAfter: &four, Operation: "tool", CreatedAt: now}
	assert.Equal(t, entity.Charge{ID: 5, ServiceID: 1, RequestID: "x", OrgID: "o", UserID: "u", Credits: 2, Operation: "tool", Balance: 3, Available: &four, CreatedAt: now},
		FromLedgerEntryModelToChargeEntity(spend))
	refusal := model.LedgerEntry{ID: 6, ServiceID: 1, RequestID: &x, EntryType: model.EntryTypeRefusal, RefusalReason: model.RefusalReasonUserLimit, BalanceAfter: 1}
	assert.Equal(t, entity.Charge{ID: 6, ServiceID: 1, RequestID: "x", Refusal: entity.RefusalUserLimit, Balance: 1}, FromLedgerEntryModelToChargeEntity(refusal))
	assert.Equal(t, entity.RefusalOrgLimit, FromLedgerEntryModelToChargeEntity(model.LedgerEntry{RefusalReason: model.RefusalReasonOrgLimit}).Refusal)
	assert.Equal(t, entity.RefusalNoPlan, FromLedgerEntryModelToChargeEntity(model.LedgerEntry{RefusalReason: model.RefusalReasonNoPlan}).Refusal)

	refund := model.LedgerEntry{ID: 7, ServiceID: 1, RequestID: &r, RefundOf: &spend.ID, OrgID: "o", UserID: "u", EntryType: model.EntryTypeRefund, Amount: 2, BalanceAfter: 5, AvailableAfter: &six, Operation: "tool", CreatedAt: now}
	assert.Equal(t, entity.Refund{ID: 7, ServiceID: 1, RequestID: "r", ChargeRequestID: "x", OrgID: "o", UserID: "u", Credits: 2, Operation: "tool", Balance: 5, Available: &six, CreatedAt: now},
		FromLedgerEntryModelToRefundEntity(refund, "x"))
}

func TestLedgerEntryMappers(t *testing.T) {
	now := time.Now()
	r := "r"
	m := model.LedgerEntry{ID: 6, ServiceID: 1, RequestID: &r, OrgID: "o", UserID: "u", EntryType: model.EntryTypeSpend, Amount: -1, BalanceAfter: 9, ActorType: model.ActorTypeService, Operation: "tool", CreatedAt: now}
	e := entity.LedgerEntry{ID: 6, ServiceID: 1, RequestID: "r", OrgID: "o", UserID: "u", Kind: entity.LedgerKindSpend, Amount: -1, BalanceAfter: 9, Actor: entity.ActorKindService, Operation: "tool", CreatedAt: now}
	assert.Equal(t, e, FromLedgerEntryModelToLedgerEntryEntity(m))
	assert.Equal(t, m, FromLedgerEntryEntityToLedgerEntryModel(e))
	m.RequestID, e.RequestID = nil, ""
	assert.Equal(t, e, FromLedgerEntryModelToLedgerEntryEntity(m), "a system entry has no request")
	assert.Equal(t, m, FromLedgerEntryEntityToLedgerEntryModel(e))
	assert.Equal(t, []entity.LedgerEntry{e}, FromLedgerEntryModelsToLedgerEntryEntities([]model.LedgerEntry{m}))
	assert.Empty(t, FromLedgerEntryModelsToLedgerEntryEntities(nil))
}

func TestTypeMappers(t *testing.T) {
	for typ, kind := range map[model.BucketType]entity.BucketKind{model.BucketTypeMonthly: "monthly", model.BucketTypeGrant: "grant"} {
		assert.Equal(t, kind, FromBucketTypeModelToBucketKindEntity(typ))
		assert.Equal(t, typ, FromBucketKindEntityToBucketTypeModel(kind))
	}
	assert.Empty(t, FromBucketTypeModelToBucketKindEntity(0))
	assert.Zero(t, FromBucketKindEntityToBucketTypeModel("nope"))

	for typ, kind := range map[model.EntryType]entity.LedgerKind{
		model.EntryTypeSpend: "spend", model.EntryTypeRefund: "refund", model.EntryTypeGrant: "grant",
		model.EntryTypeRenewal: "renewal", model.EntryTypeLimit: "limit", model.EntryTypeExpiry: "expiry",
	} {
		assert.Equal(t, kind, FromEntryTypeModelToLedgerKindEntity(typ))
		assert.Equal(t, typ, FromLedgerKindEntityToEntryTypeModel(kind))
	}
	assert.Empty(t, FromEntryTypeModelToLedgerKindEntity(0))
	assert.Zero(t, FromLedgerKindEntityToEntryTypeModel("nope"))

	for typ, kind := range map[model.ActorType]entity.ActorKind{
		model.ActorTypeService: "service", model.ActorTypeAdmin: "admin", model.ActorTypeScheduler: "scheduler",
	} {
		assert.Equal(t, kind, FromActorTypeModelToActorKindEntity(typ))
		assert.Equal(t, typ, FromActorKindEntityToActorTypeModel(kind))
	}
	assert.Empty(t, FromActorTypeModelToActorKindEntity(0))
	assert.Zero(t, FromActorKindEntityToActorTypeModel("nope"))
}
