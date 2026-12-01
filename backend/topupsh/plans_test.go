// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package topupsh

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// asProduct sets the client's product, as Config.Product does.
func asProduct(c *Client) *Client {
	c.product = "mesher"
	return c
}

func TestPlans(t *testing.T) {
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		var got request
		c := asProduct(serve(t, &got, http.StatusOK, `{"product":"mesher","plans":[{"name":"pro","limits":[{"scope":"org","window":"fixed","unit":"month","count":1,"credits":1000}],"createdAt":"2026-12-01T00:00:00Z","updatedAt":"2026-12-01T00:00:00Z"}]}`))
		plans, err := c.Plans(ctx)
		require.NoError(t, err)
		at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		assert.Equal(t, []Plan{{
			Name:      "pro",
			Limits:    []PlanLimit{{Scope: "org", Window: "fixed", Unit: "month", Count: 1, Credits: 1000}},
			CreatedAt: at, UpdatedAt: at,
		}}, plans)
		assert.Equal(t, request{method: http.MethodGet, path: "/api/v1/products/mesher/plans", auth: "Bearer tpk_x"}, got)
	})
	t.Run("unavailable", func(t *testing.T) {
		_, err := asProduct(unavailable(t)).Plans(ctx)
		assert.ErrorIs(t, err, ErrUnavailable)
	})
}

func TestSavePlan(t *testing.T) {
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		var got request
		c := asProduct(serve(t, &got, http.StatusOK, `{"product":"mesher","name":"pro","limits":[{"scope":"user","window":"session","unit":"hour","count":5,"credits":50}]}`))
		limits := []PlanLimit{{Scope: "user", Window: "session", Unit: "hour", Count: 5, Credits: 50}}
		p, err := c.SavePlan(ctx, "pro", limits)
		require.NoError(t, err)
		assert.Equal(t, &Plan{Name: "pro", Limits: limits}, p)
		assert.Equal(t, http.MethodPut, got.method)
		assert.Equal(t, "/api/v1/products/mesher/plans/pro", got.path)
		assert.Equal(t, map[string]any{"limits": []any{map[string]any{"scope": "user", "window": "session", "unit": "hour", "count": float64(5), "credits": float64(50)}}}, got.body)
	})
	t.Run("nil limits are no limit", func(t *testing.T) {
		var got request
		c := asProduct(serve(t, &got, http.StatusOK, `{"name":"free","limits":[]}`))
		_, err := c.SavePlan(ctx, "free", nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{"limits": []any{}}, got.body)
	})
	t.Run("refused", func(t *testing.T) {
		var got request
		c := asProduct(serve(t, &got, http.StatusBadRequest, `{"error":"invalid plan name"}`))
		_, err := c.SavePlan(ctx, "bad name", nil)
		assert.Equal(t, &APIError{StatusCode: http.StatusBadRequest, Message: "invalid plan name"}, err)
	})
}

func TestDeletePlan(t *testing.T) {
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		var got request
		c := asProduct(serve(t, &got, http.StatusNoContent, ``))
		require.NoError(t, c.DeletePlan(ctx, "pro"))
		assert.Equal(t, http.MethodDelete, got.method)
		assert.Equal(t, "/api/v1/products/mesher/plans/pro", got.path)
	})
	t.Run("in use", func(t *testing.T) {
		var got request
		c := asProduct(serve(t, &got, http.StatusConflict, `{"error":"plan is in use"}`))
		assert.Equal(t, &APIError{StatusCode: http.StatusConflict, Message: "plan is in use"}, c.DeletePlan(ctx, "pro"))
	})
}

func TestSetDefaultPlan(t *testing.T) {
	ctx := context.Background()
	var got request
	c := asProduct(serve(t, &got, http.StatusOK, `{"product":"mesher","defaultPlan":"pro"}`))
	require.NoError(t, c.SetDefaultPlan(ctx, "pro"))
	assert.Equal(t, http.MethodPut, got.method)
	assert.Equal(t, "/api/v1/products/mesher/defaults", got.path)
	assert.Equal(t, map[string]any{"plan": "pro"}, got.body)

	require.NoError(t, c.SetDefaultPlan(ctx, ""))
	assert.Equal(t, map[string]any{"plan": nil}, got.body, "an empty plan sets none")
}

func TestAssignPlan(t *testing.T) {
	ctx := context.Background()
	t.Run("org", func(t *testing.T) {
		var got request
		c := asProduct(serve(t, &got, http.StatusOK, `{"product":"mesher","org":"o1","plan":"pro"}`))
		require.NoError(t, c.AssignPlan(ctx, "o1", "", "pro"))
		assert.Equal(t, http.MethodPut, got.method)
		assert.Equal(t, "/api/v1/orgs/o1/plan", got.path)
		assert.Equal(t, map[string]any{"product": "mesher", "plan": "pro"}, got.body)
	})
	t.Run("user off its own plan", func(t *testing.T) {
		var got request
		c := asProduct(serve(t, &got, http.StatusOK, `{"product":"mesher","org":"o1","user":"u1","plan":null}`))
		require.NoError(t, c.AssignPlan(ctx, "o1", "u1", ""))
		assert.Equal(t, "/api/v1/orgs/o1/users/u1/plan", got.path)
		assert.Equal(t, map[string]any{"product": "mesher", "plan": nil}, got.body)
	})
	t.Run("ids are escaped", func(t *testing.T) {
		var escaped string
		c := asProduct(newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			escaped = r.URL.EscapedPath()
			_, _ = w.Write([]byte(`{}`))
		}))
		require.NoError(t, c.AssignPlan(ctx, "acme/eu", "a b", "pro"))
		assert.Equal(t, "/api/v1/orgs/acme%2Feu/users/a%20b/plan", escaped)
	})
}

func TestGrant(t *testing.T) {
	ctx := context.Background()
	t.Run("ok, with a generated request id", func(t *testing.T) {
		var got request
		c := asProduct(serve(t, &got, http.StatusCreated, `{"id":"g1","requestId":"gen","product":"mesher","org":"o1","user":"u1","credits":5,"remaining":5,"createdAt":"2026-12-01T00:00:00Z","expiresAt":"2027-01-02T00:00:00Z","balanceAfter":5}`))
		rs, err := c.Grant(ctx, GrantRequest{Org: "o1", User: "u1", Credits: 5})
		require.NoError(t, err)
		assert.Equal(t, &GrantResult{
			Grant: Grant{
				ID: "g1", Credits: 5, Remaining: 5,
				CreatedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), ExpiresAt: time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC),
			},
			RequestID: "gen", Org: "o1", User: "u1", BalanceAfter: 5,
		}, rs)
		assert.Equal(t, http.MethodPost, got.method)
		assert.Equal(t, "/api/v1/grants", got.path)
		assert.Equal(t, "mesher", got.body["product"])
		assert.Len(t, got.body["requestId"], 26)
		assert.Equal(t, float64(5), got.body["credits"])
	})
	t.Run("request id kept", func(t *testing.T) {
		var got request
		c := asProduct(serve(t, &got, http.StatusCreated, `{}`))
		_, err := c.Grant(ctx, GrantRequest{RequestID: "mine", Org: "o1", User: "u1", Credits: 5})
		require.NoError(t, err)
		assert.Equal(t, "mine", got.body["requestId"])
	})
	t.Run("unavailable", func(t *testing.T) {
		_, err := asProduct(unavailable(t)).Grant(ctx, GrantRequest{Org: "o1", User: "u1", Credits: 5})
		assert.ErrorIs(t, err, ErrUnavailable)
	})
}

func TestPlanCalls_NeedProduct(t *testing.T) {
	ctx := context.Background()
	var got request
	c := serve(t, &got, http.StatusOK, `{}`)
	_, err := c.Plans(ctx)
	assert.ErrorIs(t, err, ErrInvalidConfig)
	_, err = c.SavePlan(ctx, "pro", nil)
	assert.ErrorIs(t, err, ErrInvalidConfig)
	assert.ErrorIs(t, c.DeletePlan(ctx, "pro"), ErrInvalidConfig)
	assert.ErrorIs(t, c.SetDefaultPlan(ctx, "pro"), ErrInvalidConfig)
	assert.ErrorIs(t, c.AssignPlan(ctx, "o1", "", "pro"), ErrInvalidConfig)
	_, err = c.Grant(ctx, GrantRequest{})
	assert.ErrorIs(t, err, ErrInvalidConfig)
	assert.Empty(t, got.method, "nothing was sent")
}

func TestNew_Product(t *testing.T) {
	c, err := New(Config{BaseURL: "https://topup.sh", APIKey: "tpk_x", Product: "mesher"})
	require.NoError(t, err)
	assert.Equal(t, "mesher", c.product)
}
