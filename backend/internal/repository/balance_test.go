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

var _readAt = time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)

func newBalanceDB(t *testing.T) (*gorm.DB, BalanceRepository) {
	t.Helper()
	db, _ := newCreditDB(t)
	_, err := NewServiceRepository(db).FindOrCreateService(context.Background(), model.Service{ID: 2, Name: "tmphost"})
	require.NoError(t, err)
	return db, NewBalanceRepository(db)
}

func bucket(id int64, org, user, kind string, amount, remaining int64, createdAt, expiresAt time.Time) model.CreditBucket {
	return model.CreditBucket{
		ID: id, CreatedAt: createdAt, ServiceID: 1, OrgID: org, UserID: user,
		BucketType: _bucketTypes[kind], Amount: amount, Remaining: remaining, ExpiresAt: expiresAt,
	}
}

func TestBalanceRepository_GetBalance(t *testing.T) {
	ctx := context.Background()

	t.Run("no plan", func(t *testing.T) {
		_, repo := newBalanceDB(t)
		b, err := repo.GetBalance(ctx, 1, "o1", "u1", _readAt)
		require.NoError(t, err)
		assert.Equal(t, "mesher", b.Service.Name)
		assert.Equal(t, SubjectPlans{}, b.Plans)
		assert.Empty(t, b.Windows)
		assert.Empty(t, b.Buckets)
	})

	t.Run("plans, windows and buckets", func(t *testing.T) {
		db, repo := newBalanceDB(t)
		enableService(t, db)
		setPlan(t, db, "team", orgMonth(100), userSession5h(20))
		charges := NewChargeRepository(db)
		next := ids()
		for _, c := range []model.LedgerEntry{newCharge("r1", "u1", 3, _readAt.Add(-time.Hour)), newCharge("r2", "u2", 4, _readAt.Add(-time.Hour))} {
			_, err := charges.Charge(ctx, c, next)
			require.NoError(t, err)
		}
		storeBuckets(t, db,
			bucket(11, "o1", "u1", "grant", 7, 7, _readAt.Add(-time.Hour), _readAt.AddDate(0, 1, 0)),
			bucket(10, "o1", "u1", "grant", 2, 2, _readAt.AddDate(0, 0, -2), _readAt.AddDate(0, 0, 1)),
			bucket(12, "o1", "u1", "grant", 3, 3, _readAt.AddDate(0, -1, -1), _readAt.Add(-time.Second)),                                                                               // expired
			bucket(13, "o1", "u2", "grant", 5, 1, _readAt, _readAt.AddDate(0, 1, 0)),                                                                                                   // another user of the org
			bucket(15, "o2", "u1", "grant", 5, 5, _readAt, _readAt.AddDate(0, 1, 0)),                                                                                                   // another org
			model.CreditBucket{ID: 16, CreatedAt: _readAt, ServiceID: 2, OrgID: "o1", UserID: "u1", BucketType: model.BucketTypeGrant, Amount: 9, ExpiresAt: _readAt.AddDate(0, 1, 0)}, // another service
		)

		b, err := repo.GetBalance(ctx, 1, "o1", "u1", _readAt)
		require.NoError(t, err)
		require.NotNil(t, b.Plans.User)
		assert.Equal(t, "team", b.Plans.User.Name)
		assert.Same(t, b.Plans.User, b.Plans.Org, "the user is on the org's plan")
		require.Len(t, b.Windows, 2)
		assert.Equal(t, orgMonth(100).LimitScope, b.Windows[0].Limit.LimitScope, "org limits first")
		assert.Equal(t, int64(7), b.Windows[0].Usage.Used, "u1's 3 and u2's 4")
		assert.Equal(t, _novStart, b.Windows[0].Usage.StartedAt.UTC())
		assert.Equal(t, int64(3), b.Windows[1].Usage.Used)
		assert.Equal(t, _readAt.Add(4*time.Hour), b.Windows[1].Usage.ResetsAt.UTC())
		require.Len(t, b.Buckets, 2)
		assert.Equal(t, [2]int64{10, 11}, [2]int64{b.Buckets[0].ID, b.Buckets[1].ID}, "oldest first")
		assert.Equal(t, [2]string{"o1", "u1"}, [2]string{b.Buckets[0].OrgID, b.Buckets[0].UserID})

		b, err = repo.GetBalance(ctx, 1, "o1", "u3", _readAt)
		require.NoError(t, err)
		require.Len(t, b.Windows, 2)
		assert.Zero(t, b.Windows[1].Usage.ID, "u3 has not started a session")
		assert.True(t, b.Windows[1].Usage.ResetsAt.IsZero())
	})

	t.Run("unknown service", func(t *testing.T) {
		_, repo := newBalanceDB(t)
		_, err := repo.GetBalance(ctx, 99, "o1", "u1", _readAt)
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("db errors", func(t *testing.T) {
		for _, kind := range []string{"query", "row"} {
			for nth := 1; ; nth++ {
				db, repo := newBalanceDB(t)
				setPlan(t, db, "team", orgMonth(100), userSession5h(20))
				failNth(t, db, kind, nth)
				_, err := repo.GetBalance(ctx, 1, "o1", "u1", _readAt)
				if err == nil {
					break
				}
				assert.ErrorIs(t, err, errDB, "%s %d", kind, nth)
			}
		}
	})
}

func TestBalanceRepository_ListLedgerEntries(t *testing.T) {
	ctx := context.Background()
	db, repo := newBalanceDB(t)
	entries := []model.LedgerEntry{
		{ID: 1, CreatedAt: _readAt, ServiceID: 1, OrgID: "o1", UserID: "u1", EntryType: model.EntryTypeGrant, Amount: 5, BalanceAfter: 5, ActorType: model.ActorTypeAdmin},
		{ID: 2, CreatedAt: _readAt, ServiceID: 1, OrgID: "o1", UserID: "u2", EntryType: model.EntryTypeGrant, Amount: 3, BalanceAfter: 3, ActorType: model.ActorTypeAdmin},
		{ID: 3, CreatedAt: _readAt, ServiceID: 2, OrgID: "o1", UserID: "u1", EntryType: model.EntryTypeGrant, Amount: 4, BalanceAfter: 4, ActorType: model.ActorTypeAdmin},
		{ID: 4, CreatedAt: _readAt, ServiceID: 1, OrgID: "o2", UserID: "u1", EntryType: model.EntryTypeGrant, Amount: 2, BalanceAfter: 2, ActorType: model.ActorTypeAdmin},
		{ID: 5, CreatedAt: _readAt, ServiceID: 1, OrgID: "o1", UserID: "u1", EntryType: model.EntryTypeSpend, Amount: -1, BalanceAfter: 4, ActorType: model.ActorTypeService, Operation: "tool"},
		{ID: 6, CreatedAt: _readAt, ServiceID: 1, OrgID: "o1", UserID: "u1", EntryType: model.EntryTypeRefusal, BalanceAfter: 4, ActorType: model.ActorTypeService, Operation: "tool"},
	}
	storeEntries(t, db, entries...)

	ids := func(f LedgerFilter) []int64 {
		t.Helper()
		rows, err := repo.ListLedgerEntries(ctx, f)
		require.NoError(t, err)
		out := make([]int64, len(rows))
		for i, r := range rows {
			out[i] = r.ID
		}
		return out
	}
	assert.Equal(t, []int64{5, 4, 3, 2, 1}, ids(LedgerFilter{Limit: 10}), "everything but refusals, newest first")
	assert.Equal(t, []int64{5, 4, 2, 1}, ids(LedgerFilter{ServiceID: 1, Limit: 10}))
	assert.Equal(t, []int64{5, 3, 2, 1}, ids(LedgerFilter{OrgID: "o1", Limit: 10}))
	assert.Equal(t, []int64{5, 1}, ids(LedgerFilter{ServiceID: 1, OrgID: "o1", UserID: "u1", Limit: 10}))
	assert.Equal(t, []int64{5, 2, 1}, ids(LedgerFilter{ServiceID: 1, OrgID: "o1", Limit: 10}))
	assert.Equal(t, []int64{5, 3, 1}, ids(LedgerFilter{OrgID: "o1", UserID: "u1", Limit: 10}), "the user in every service")
	assert.Equal(t, []int64{4, 3}, ids(LedgerFilter{BeforeID: 5, Limit: 2}), "a page after the cursor")

	rows, err := repo.ListLedgerEntries(ctx, LedgerFilter{ServiceID: 2, Limit: 1})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "tmphost", rows[0].ServiceName)
	assert.Equal(t, [2]string{"o1", "u1"}, [2]string{rows[0].OrgID, rows[0].UserID}, "read back from the mapping")
	assert.Equal(t, entries[2].Amount, rows[0].Amount)
	assert.Equal(t, entries[2].ActorType, rows[0].ActorType)
	assert.True(t, entries[2].CreatedAt.Equal(rows[0].CreatedAt))

	failNth(t, db, "row", 1)
	_, err = repo.ListLedgerEntries(ctx, LedgerFilter{Limit: 1})
	assert.ErrorIs(t, err, errDB)
}
