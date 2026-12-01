// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package creditadmin

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/model"
	"github.com/topupsh/topupsh-tracker/backend/internal/repository"
)

// TestCallerProduct checks that a product's key manages only its own
// product: every call it may make refuses another product, and an unknown
// one, with ErrForbidden before touching anything else.
func TestCallerProduct(t *testing.T) {
	ctx := context.Background()
	calls := map[string]func(c Controller, caller int64, product string) error{
		"ListPlans": func(c Controller, caller int64, product string) error {
			_, err := c.ListPlans(ctx, &entity.ListPlansRequest{ProductName: product, CallerProductID: caller})
			return err
		},
		"SavePlan": func(c Controller, caller int64, product string) error {
			_, err := c.SavePlan(ctx, &entity.SavePlanRequest{ProductName: product, CallerProductID: caller, Name: "pro"})
			return err
		},
		"DeletePlan": func(c Controller, caller int64, product string) error {
			_, err := c.DeletePlan(ctx, &entity.DeletePlanRequest{ProductName: product, CallerProductID: caller, Name: "pro"})
			return err
		},
		"AssignPlan": func(c Controller, caller int64, product string) error {
			_, err := c.AssignPlan(ctx, &entity.AssignPlanRequest{ProductName: product, CallerProductID: caller, OrgID: "o1", Plan: "pro"})
			return err
		},
		"CreateGrant": func(c Controller, caller int64, product string) error {
			_, err := c.CreateGrant(ctx, &entity.CreateGrantRequest{ProductName: product, CallerProductID: caller, OrgID: "o1", UserID: "u1", Credits: 5})
			return err
		},
		"SetProductDefaults": func(c Controller, caller int64, product string) error {
			_, err := c.SetProductDefaults(ctx, &entity.SetProductDefaultsRequest{ProductName: product, CallerProductID: caller, Plan: "pro"})
			return err
		},
	}
	for name, call := range calls {
		t.Run(name+" another product", func(t *testing.T) {
			c, d := newController(t)
			d.products.EXPECT().FindProductByName(ctx, "mesher").Return(_mesher, nil)
			assert.ErrorIs(t, call(c, 8, "mesher"), ErrForbidden)
		})
		t.Run(name+" unknown product", func(t *testing.T) {
			c, d := newController(t)
			d.products.EXPECT().FindProductByName(ctx, "nope").Return(model.Product{}, repository.ErrNotFound)
			assert.ErrorIs(t, call(c, 7, "nope"), ErrForbidden)
		})
		t.Run(name+" lookup fails", func(t *testing.T) {
			c, d := newController(t)
			d.products.EXPECT().FindProductByName(ctx, "mesher").Return(model.Product{}, errBoom)
			err := call(c, 7, "mesher")
			assert.ErrorIs(t, err, errBoom)
			assert.NotErrorIs(t, err, ErrForbidden)
		})
	}

	t.Run("own product", func(t *testing.T) {
		c, d := newController(t)
		d.products.EXPECT().FindProductByName(ctx, "mesher").Return(_mesher, nil)
		d.plans.EXPECT().ListPlans(ctx, int64(7)).Return(nil, nil)
		rs, err := c.ListPlans(ctx, &entity.ListPlansRequest{ProductName: "mesher", CallerProductID: 7})
		require.NoError(t, err)
		assert.Equal(t, "mesher", rs.Product.Name)
	})

	t.Run("grant by the product names the product as actor", func(t *testing.T) {
		c, d := newController(t)
		d.products.EXPECT().FindProductByName(ctx, "mesher").Return(_mesher, nil)
		d.ids.EXPECT().NextID().Return(int64(1)).Times(2)
		d.credits.EXPECT().CreateGrant(ctx, gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, b model.CreditBucket, e model.LedgerEntry, _ func() int64) (model.CreditBucket, model.LedgerEntry, error) {
				assert.Equal(t, model.ActorTypeProduct, e.ActorType)
				return b, e, nil
			})
		rs, err := c.CreateGrant(ctx, &entity.CreateGrantRequest{ProductName: "mesher", CallerProductID: 7, OrgID: "o1", UserID: "u1", Credits: 5})
		require.NoError(t, err)
		assert.Equal(t, entity.ActorKindProduct, rs.LedgerEntry.Actor)
	})
}
