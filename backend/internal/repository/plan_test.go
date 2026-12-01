// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

func newPlanDB(t *testing.T) (*gorm.DB, PlanRepository) {
	t.Helper()
	db, _ := newCreditDB(t)
	return db, NewPlanRepository(db)
}

// assignmentOf returns the plan ID of service 1's org o1, or of its user,
// and whether there is one.
func assignmentOf(t *testing.T, db *gorm.DB, user string) (int64, bool) {
	t.Helper()
	var userID int64
	if user != "" {
		userID = UserMappingID(1, "o1", user)
	}
	var as []model.PlanAssignment
	require.NoError(t, db.Where("service_id = 1 AND org_mapping_id = ? AND user_mapping_id = ?", OrgMappingID(1, "o1"), userID).Find(&as).Error)
	if len(as) == 0 {
		return 0, false
	}
	return as[0].PlanID, true
}

func TestPlanRepository_SaveAndList(t *testing.T) {
	ctx := context.Background()
	db, repo := newPlanDB(t)

	plans, err := repo.ListPlans(ctx, 1)
	require.NoError(t, err)
	assert.Empty(t, plans)

	pro, err := repo.SavePlan(ctx, model.Plan{ID: 10, ServiceID: 1, Name: "pro", Limits: []model.PlanLimit{userWeek(100), userSession5h(0), orgMonth(1000)}}, idsFrom(100))
	require.NoError(t, err)
	assert.Equal(t, int64(10), pro.ID)
	require.Len(t, pro.Limits, 3)
	assert.Equal(t, model.LimitScopeOrg, pro.Limits[0].LimitScope, "org limits first, then by window length")
	assert.Equal(t, [2]any{model.PeriodUnitHour, int64(0)}, [2]any{pro.Limits[1].PeriodUnit, pro.Limits[1].Credits}, "a 0 limit is stored")
	assert.Equal(t, model.PeriodUnitWeek, pro.Limits[2].PeriodUnit)
	for _, l := range pro.Limits {
		assert.Equal(t, int64(10), l.PlanID)
	}

	// Saving again keeps the plan and replaces its limits.
	pro, err = repo.SavePlan(ctx, model.Plan{ID: 11, ServiceID: 1, Name: "pro", Limits: []model.PlanLimit{userWeek(200)}}, idsFrom(200))
	require.NoError(t, err)
	assert.Equal(t, int64(10), pro.ID)
	require.Len(t, pro.Limits, 1)
	assert.Equal(t, int64(200), pro.Limits[0].Credits)
	var n int64
	require.NoError(t, db.Model(&model.PlanLimit{}).Count(&n).Error)
	assert.Equal(t, int64(1), n, "the old limits are gone")

	ultra, err := repo.SavePlan(ctx, model.Plan{ID: 12, ServiceID: 1, Name: "ultra"}, idsFrom(300))
	require.NoError(t, err)
	assert.Empty(t, ultra.Limits, "a plan without limits is unlimited")
	_, err = NewServiceRepository(db).FindOrCreateService(ctx, model.Service{ID: 2, Name: "tmphost"})
	require.NoError(t, err)
	_, err = repo.SavePlan(ctx, model.Plan{ID: 13, ServiceID: 2, Name: "pro", Limits: []model.PlanLimit{userWeek(1)}}, idsFrom(400))
	require.NoError(t, err)

	plans, err = repo.ListPlans(ctx, 1)
	require.NoError(t, err)
	require.Len(t, plans, 2)
	assert.Equal(t, [2]string{"pro", "ultra"}, [2]string{plans[0].Name, plans[1].Name})
	assert.Len(t, plans[0].Limits, 1)
	assert.Empty(t, plans[1].Limits)

	_, err = repo.SavePlan(ctx, model.Plan{ID: 14, ServiceID: 9, Name: "pro"}, idsFrom(500))
	assert.ErrorIs(t, err, ErrNotFound)

	fixed5h := lim(model.LimitScopeUser, model.WindowTypeFixed, model.PeriodUnitHour, 5, 1)
	both, err := repo.SavePlan(ctx, model.Plan{ID: 15, ServiceID: 1, Name: "both", Limits: []model.PlanLimit{userSession5h(1), fixed5h, userWeek(9), lim(model.LimitScopeUser, model.WindowTypeFixed, model.PeriodUnitHour, 1, 1)}}, idsFrom(600))
	require.NoError(t, err)
	got := make([][2]int32, len(both.Limits))
	for i, l := range both.Limits {
		got[i] = [2]int32{int32(l.PeriodUnit)*10 + l.PeriodCount, int32(l.WindowType)}
	}
	assert.Equal(t, [][2]int32{{11, 1}, {15, 1}, {15, 2}, {31, 1}}, got, "shorter windows first, fixed before session")
}

func TestPlanRepository_AssignPlan(t *testing.T) {
	ctx := context.Background()
	db, repo := newPlanDB(t)
	pro := savePlan(t, db, "pro", userWeek(1))
	maxPlan := savePlan(t, db, "max", userWeek(2))

	require.NoError(t, repo.AssignPlan(ctx, 1, "o1", "", "pro", _chargeAt, _planIDs))
	id, ok := assignmentOf(t, db, "")
	assert.True(t, ok)
	assert.Equal(t, pro.ID, id)
	require.NoError(t, repo.AssignPlan(ctx, 1, "o1", "", "max", _chargeAt, _planIDs))
	id, _ = assignmentOf(t, db, "")
	assert.Equal(t, maxPlan.ID, id, "reassigning updates the org's row")

	require.NoError(t, repo.AssignPlan(ctx, 1, "o1", "u1", "pro", _chargeAt, _planIDs))
	id, ok = assignmentOf(t, db, "u1")
	assert.True(t, ok)
	assert.Equal(t, pro.ID, id)
	ms, err := externalIDs(db, 1, []int64{UserMappingID(1, "o1", "u1")})
	require.NoError(t, err)
	assert.Equal(t, "u1", ms[UserMappingID(1, "o1", "u1")].UserID, "the user is mapped")

	require.NoError(t, repo.AssignPlan(ctx, 1, "o1", "u1", "", _chargeAt, _planIDs))
	_, ok = assignmentOf(t, db, "u1")
	assert.False(t, ok, "an empty plan takes the user off theirs")
	_, ok = assignmentOf(t, db, "")
	assert.True(t, ok, "the org keeps its plan")

	assert.ErrorIs(t, repo.AssignPlan(ctx, 1, "o1", "", "nope", _chargeAt, _planIDs), ErrNotFound)
	assert.ErrorIs(t, repo.AssignPlan(ctx, 9, "o1", "", "pro", _chargeAt, _planIDs), ErrNotFound)
}

func TestPlanRepository_SetDefaultPlan(t *testing.T) {
	ctx := context.Background()
	db, repo := newPlanDB(t)
	pro := savePlan(t, db, "pro")

	s, err := repo.SetDefaultPlan(ctx, 1, "pro")
	require.NoError(t, err)
	require.NotNil(t, s.DefaultPlanID)
	assert.Equal(t, pro.ID, *s.DefaultPlanID)
	stored, err := NewServiceRepository(db).FindServiceByName(ctx, "mesher")
	require.NoError(t, err)
	assert.Equal(t, s.DefaultPlanID, stored.DefaultPlanID)

	s, err = repo.SetDefaultPlan(ctx, 1, "")
	require.NoError(t, err)
	assert.Nil(t, s.DefaultPlanID)
	stored, err = NewServiceRepository(db).FindServiceByName(ctx, "mesher")
	require.NoError(t, err)
	assert.Nil(t, stored.DefaultPlanID, "NULL is written")

	_, err = repo.SetDefaultPlan(ctx, 1, "nope")
	assert.ErrorIs(t, err, ErrNotFound)
	_, err = repo.SetDefaultPlan(ctx, 9, "")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestPlanRepository_DeletePlan(t *testing.T) {
	ctx := context.Background()
	db, repo := newPlanDB(t)
	savePlan(t, db, "pro", userWeek(1))
	savePlan(t, db, "max", userWeek(2))
	savePlan(t, db, "free", userWeek(3))
	assign(t, db, "o1", "u1", "max")
	_, err := repo.SetDefaultPlan(ctx, 1, "free")
	require.NoError(t, err)

	assert.ErrorIs(t, repo.DeletePlan(ctx, 1, "max"), ErrPlanInUse, "a user is on it")
	assert.ErrorIs(t, repo.DeletePlan(ctx, 1, "free"), ErrPlanInUse, "it is the default")
	assert.ErrorIs(t, repo.DeletePlan(ctx, 1, "nope"), ErrNotFound)
	assert.ErrorIs(t, repo.DeletePlan(ctx, 9, "pro"), ErrNotFound)

	require.NoError(t, repo.DeletePlan(ctx, 1, "pro"))
	plans, err := repo.ListPlans(ctx, 1)
	require.NoError(t, err)
	assert.Len(t, plans, 2)
	var n int64
	require.NoError(t, db.Model(&model.PlanLimit{}).Count(&n).Error)
	assert.Equal(t, int64(2), n, "its limits went with it")
}

func TestPlanRepository_DBErrors(t *testing.T) {
	ctx := context.Background()
	withPro := func(t *testing.T, db *gorm.DB) { savePlan(t, db, "pro", userWeek(1)) }
	noSetup := func(*testing.T, *gorm.DB) {}
	for name, sc := range map[string]struct {
		setup func(t *testing.T, db *gorm.DB)
		act   func(repo PlanRepository) error
	}{
		"list": {withPro, func(repo PlanRepository) error { _, err := repo.ListPlans(ctx, 1); return err }},
		"save": {noSetup, func(repo PlanRepository) error {
			_, err := repo.SavePlan(ctx, model.Plan{ID: 10, ServiceID: 1, Name: "pro", Limits: []model.PlanLimit{userWeek(1)}}, idsFrom(100))
			return err
		}},
		"delete": {withPro, func(repo PlanRepository) error { return repo.DeletePlan(ctx, 1, "pro") }},
		"assign": {withPro, func(repo PlanRepository) error {
			return repo.AssignPlan(ctx, 1, "o1", "u1", "pro", _chargeAt, idsFrom(100))
		}},
		"unassign": {noSetup, func(repo PlanRepository) error { return repo.AssignPlan(ctx, 1, "o1", "", "", _chargeAt, idsFrom(100)) }},
		"default":  {withPro, func(repo PlanRepository) error { _, err := repo.SetDefaultPlan(ctx, 1, "pro"); return err }},
	} {
		for _, kind := range []string{"query", "row", "create", "update", "delete"} {
			for nth := 1; ; nth++ {
				db, repo := newPlanDB(t)
				sc.setup(t, db)
				if kind == "delete" {
					require.NoError(t, db.Callback().Delete().Before("gorm:delete").Register("test:fail_nth", failAt(nth)))
				} else {
					failNth(t, db, kind, nth)
				}
				err := sc.act(repo)
				if err == nil {
					break
				}
				assert.ErrorIs(t, err, errDB, "%s: %s #%d", name, kind, nth)
			}
		}
	}
}

// failAt returns a callback that fails the nth call it sees.
func failAt(nth int) func(*gorm.DB) {
	var calls int
	return func(d *gorm.DB) {
		if calls++; calls == nth {
			_ = d.AddError(errDB)
		}
	}
}
