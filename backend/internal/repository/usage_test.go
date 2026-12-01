// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
)

// newUsageDB returns a DB with the services mesher (1) and tmphost (2),
// and mesher's plans free (the default: 4 a month per user), team (100 a
// month per org, 20 per 5h session per user) and max (50 a week per user):
//   - o1 is on team; u1 spent 3 and holds a 5 credit grant, u2 spent 10;
//     u4 is on max and spent nothing.
//   - o2 is on the default; u3 spent 1 and holds an expired grant.
//   - o3 is on team without usage; tmphost's windows are not mesher's.
func newUsageDB(t *testing.T) (*gorm.DB, UsageRepository, model.Service) {
	t.Helper()
	ctx := context.Background()
	db, _ := newCreditDB(t)
	enableService(t, db)
	_, err := NewServiceRepository(db).FindOrCreateService(ctx, model.Service{ID: 2, Name: "tmphost"})
	require.NoError(t, err)
	savePlan(t, db, "free", userMonth(4))
	setPlan(t, db, "team", orgMonth(100), userSession5h(20))
	savePlan(t, db, "max", userWeek(50))
	mesher, err := NewPlanRepository(db).SetDefaultPlan(ctx, 1, "free")
	require.NoError(t, err)
	assign(t, db, "o3", "", "team")
	assign(t, db, "o1", "u4", "max")
	o2 := newCharge("r3", "u3", 1, _readAt.Add(-time.Hour))
	o2.OrgID = "o2"
	charges := NewChargeRepository(db)
	next := ids()
	for _, c := range []model.LedgerEntry{newCharge("r1", "u1", 3, _readAt.Add(-time.Hour)), newCharge("r2", "u2", 10, _readAt.Add(-time.Hour)), o2} {
		_, err := charges.Charge(ctx, c, next)
		require.NoError(t, err)
	}
	storeBuckets(t, db,
		bucket(11, "o1", "u1", "grant", 5, 5, _readAt.Add(-time.Hour), _readAt.AddDate(0, 1, 0)),
		bucket(14, "o2", "u3", "grant", 9, 9, _readAt.AddDate(0, -1, 0), _readAt.Add(-time.Second)),
	)
	require.NoError(t, db.Create(&model.WindowUsage{
		ID: 19, ServiceID: 2, OrgMappingID: 7, UserMappingID: 8, WindowType: model.WindowTypeFixed, PeriodUnit: model.PeriodUnitMonth, PeriodCount: 1,
		StartedAt: _novStart, ResetsAt: _novStart.AddDate(0, 1, 0), Used: 3,
	}).Error)
	return db, NewUsageRepository(db), mesher
}

func TestUsageRepository_ListOrgUsage(t *testing.T) {
	ctx := context.Background()
	_, repo, mesher := newUsageDB(t)

	orgs, err := repo.ListOrgUsage(ctx, mesher, _readAt)
	require.NoError(t, err)
	require.Len(t, orgs, 3)
	assert.Equal(t, [3]any{"o1", "team", true}, [3]any{orgs[0].OrgID, orgs[0].Plan.Name, orgs[0].Custom})
	require.Len(t, orgs[0].Windows, 1, "the plan's org limit only")
	assert.Equal(t, int64(13), orgs[0].Windows[0].Usage.Used)
	assert.Equal(t, [3]any{"o2", "free", false}, [3]any{orgs[1].OrgID, orgs[1].Plan.Name, orgs[1].Custom}, "an org on no plan of its own gets the default")
	assert.Empty(t, orgs[1].Windows)
	assert.Equal(t, [2]any{"o3", true}, [2]any{orgs[2].OrgID, orgs[2].Custom})
	assert.Zero(t, orgs[2].Windows[0].Usage.Used)
	assert.Equal(t, _novStart, orgs[2].Windows[0].Usage.StartedAt.UTC(), "a fixed window without use has its bounds")

	orgs, err = repo.ListOrgUsage(ctx, mesher, _readAt.AddDate(0, 1, 0))
	require.NoError(t, err)
	require.Len(t, orgs, 2, "next month only the orgs on their own plan are left")
	assert.Zero(t, orgs[0].Windows[0].Usage.Used)

	orgs, err = repo.ListOrgUsage(ctx, model.Service{ID: 3}, _readAt)
	require.NoError(t, err)
	assert.Empty(t, orgs, "a service without orgs")

	mesher.DefaultPlanID = nil
	orgs, err = repo.ListOrgUsage(ctx, mesher, _readAt)
	require.NoError(t, err)
	assert.Nil(t, orgs[1].Plan, "no plan")
}

func TestUsageRepository_ListUserUsage(t *testing.T) {
	ctx := context.Background()
	_, repo, mesher := newUsageDB(t)

	users, err := repo.ListUserUsage(ctx, mesher, "", _readAt, 10)
	require.NoError(t, err)
	require.Len(t, users, 4)
	subjects := make([]string, len(users))
	for i, u := range users {
		subjects[i] = u.OrgID + "/" + u.UserID
	}
	assert.Equal(t, []string{"o1/u1", "o1/u2", "o1/u4", "o2/u3"}, subjects)
	assert.Equal(t, [2]any{"team", false}, [2]any{users[0].Plan.Name, users[0].Custom})
	require.Len(t, users[0].Windows, 1, "the plan's user limit only")
	assert.Equal(t, int64(3), users[0].Windows[0].Usage.Used)
	assert.Equal(t, int64(5), users[0].Grants)
	assert.Equal(t, int64(10), users[1].Windows[0].Usage.Used)
	assert.Equal(t, [2]any{"max", true}, [2]any{users[2].Plan.Name, users[2].Custom})
	assert.Equal(t, _weekStart, users[2].Windows[0].Usage.StartedAt.UTC())
	assert.Equal(t, [3]any{"free", int64(1), int64(0)}, [3]any{users[3].Plan.Name, users[3].Windows[0].Usage.Used, users[3].Grants}, "an expired grant doesn't count")

	users, err = repo.ListUserUsage(ctx, mesher, "o2", _readAt, 10)
	require.NoError(t, err)
	require.Len(t, users, 1)
	assert.Equal(t, "u3", users[0].UserID)

	users, err = repo.ListUserUsage(ctx, mesher, "", _readAt, 2)
	require.NoError(t, err)
	assert.Len(t, users, 2, "limit caps the list")

	mesher.DefaultPlanID = nil
	users, err = repo.ListUserUsage(ctx, mesher, "o2", _readAt, 10)
	require.NoError(t, err)
	assert.Nil(t, users[0].Plan, "no plan")
	assert.Empty(t, users[0].Windows)
}

func TestUsageRepository_DBErrors(t *testing.T) {
	ctx := context.Background()
	// Each call of the kind fails in turn, so every error return is
	// reached.
	listOrgs := func(r UsageRepository, s model.Service) error { _, err := r.ListOrgUsage(ctx, s, _readAt); return err }
	listUsers := func(r UsageRepository, s model.Service) error {
		_, err := r.ListUserUsage(ctx, s, "", _readAt, 10)
		return err
	}
	for _, tc := range []struct {
		kind string
		call func(UsageRepository, model.Service) error
	}{
		{"query", listOrgs}, {"row", listOrgs}, {"query", listUsers}, {"row", listUsers},
	} {
		for nth := 1; ; nth++ {
			db, repo, mesher := newUsageDB(t)
			failNth(t, db, tc.kind, nth)
			err := tc.call(repo, mesher)
			if err == nil {
				break // past the call's last query of this kind
			}
			assert.ErrorIs(t, err, errDB, "%s #%d", tc.kind, nth)
		}
	}
}
