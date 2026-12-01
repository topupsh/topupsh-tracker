// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
)

func TestFromHTTPRequestToSetProductEnabledRequestEntity(t *testing.T) {
	read := func(route, target, body string) *entity.SetProductEnabledRequest {
		var got *entity.SetProductEnabledRequest
		run(t, route, httptest.NewRequest(http.MethodGet, target, strings.NewReader(body)), func(c fiber.Ctx) {
			got = FromHTTPRequestToSetProductEnabledRequestEntity(c)
		})
		return got
	}
	route := "/products/:product/enabled"
	assert.Equal(t, &entity.SetProductEnabledRequest{ProductName: "mesher", Enabled: true}, read(route, "/products/mesher/enabled", `{"enabled":true}`))
	assert.Equal(t, &entity.SetProductEnabledRequest{ProductName: "mesher"}, read(route, "/products/mesher/enabled", `{"enabled":false}`))
	assert.Nil(t, read(route, "/products/mesher/enabled", `{}`), "enabled is required")
	assert.Nil(t, read(route, "/products/mesher/enabled", `nope`))
	assert.Nil(t, read("/enabled", "/enabled", `{"enabled":true}`))
}

func TestFromSetProductEnabledResponseEntityToHTTPResponse(t *testing.T) {
	got := FromSetProductEnabledResponseEntityToHTTPResponse(&entity.SetProductEnabledResponse{Product: entity.Product{ID: 7, Name: "mesher", Enabled: true}})
	assert.JSONEq(t, `{"name":"mesher","enabled":true}`, string(got))
}

func TestFromHTTPRequestToAssignPlanRequestEntity(t *testing.T) {
	read := func(route, target, body string) *entity.AssignPlanRequest {
		var got *entity.AssignPlanRequest
		run(t, route, httptest.NewRequest(http.MethodGet, target, strings.NewReader(body)), func(c fiber.Ctx) {
			got = FromHTTPRequestToAssignPlanRequestEntity(c)
		})
		return got
	}
	route, userRoute := "/orgs/:org/plan", "/orgs/:org/users/:user/plan"
	assert.Equal(t, &entity.AssignPlanRequest{ProductName: "mesher", OrgID: "o1", Plan: "pro"}, read(route, "/orgs/o1/plan", `{"product":"mesher","plan":"pro"}`))
	assert.Equal(t, &entity.AssignPlanRequest{ProductName: "mesher", OrgID: "o1", UserID: "u1", Plan: "max"}, read(userRoute, "/orgs/o1/users/u1/plan", `{"product":"mesher","plan":"max"}`))
	assert.Equal(t, &entity.AssignPlanRequest{ProductName: "mesher", OrgID: "o1"}, read(route, "/orgs/o1/plan", `{"product":"mesher","plan":null}`), "null takes the plan off")
	assert.Nil(t, read(route, "/orgs/o1/plan", `{"plan":"pro"}`), "product is required")
	assert.Nil(t, read(route, "/orgs/o1/plan", `nope`))
	assert.Nil(t, read("/plan", "/plan", `{"product":"mesher"}`))
	assert.Equal(t, &entity.AssignPlanRequest{ProductName: "mesher", OrgID: "acme/eu", UserID: "a b", Plan: "pro"},
		read(userRoute, "/orgs/acme%2Feu/users/a%20b/plan", `{"product":"mesher","plan":"pro"}`), "escaped IDs are unescaped")
	// httptest.NewRequest refuses a malformed escape, so send it as is.
	malformed := func(route, target string) *entity.AssignPlanRequest {
		var got *entity.AssignPlanRequest
		req := httptest.NewRequest(http.MethodGet, "/", strings.NewReader(`{"product":"mesher"}`))
		ran := false
		req.URL.Opaque = target
		run(t, route, req, func(c fiber.Ctx) {
			got = FromHTTPRequestToAssignPlanRequestEntity(c)
			ran = true
		})
		require.True(t, ran, "the route matched")
		return got
	}
	assert.Nil(t, malformed(route, "/orgs/bad%zz/plan"), "a malformed org escape")
	assert.Nil(t, malformed(userRoute, "/orgs/o1/users/bad%zz/plan"), "a malformed user escape")
}

func TestFromAssignPlanResponseEntityToHTTPResponse(t *testing.T) {
	got := FromAssignPlanResponseEntityToHTTPResponse(&entity.AssignPlanResponse{Product: entity.Product{Name: "mesher"}, OrgID: "o1", UserID: "u1", Plan: "pro"})
	assert.JSONEq(t, `{"product":"mesher","org":"o1","user":"u1","plan":"pro"}`, string(got))
	got = FromAssignPlanResponseEntityToHTTPResponse(&entity.AssignPlanResponse{Product: entity.Product{Name: "mesher"}, OrgID: "o1"})
	assert.JSONEq(t, `{"product":"mesher","org":"o1","plan":null}`, string(got))
}

func TestFromHTTPRequestToListPlansRequestEntity(t *testing.T) {
	read := func(route, target string) *entity.ListPlansRequest {
		var got *entity.ListPlansRequest
		run(t, route, httptest.NewRequest(http.MethodGet, target, nil), func(c fiber.Ctx) {
			got = FromHTTPRequestToListPlansRequestEntity(c)
		})
		return got
	}
	assert.Equal(t, &entity.ListPlansRequest{ProductName: "mesher"}, read("/products/:product/plans", "/products/mesher/plans"))
	assert.Nil(t, read("/plans", "/plans"))
}

var (
	_planAt    = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	_proEntity = entity.Plan{Name: "pro", CreatedAt: _planAt, UpdatedAt: _planAt, Limits: []entity.PlanLimit{
		{Scope: "user", Window: "session", Unit: "hour", Count: 5, Credits: 10},
	}}
	_proJSON = `{"name":"pro","createdAt":"2026-11-30T12:00:00Z","updatedAt":"2026-11-30T12:00:00Z","limits":[
		{"scope":"user","window":"session","unit":"hour","count":5,"credits":10}]}`
)

func TestFromListPlansResponseEntityToHTTPResponse(t *testing.T) {
	got := FromListPlansResponseEntityToHTTPResponse(&entity.ListPlansResponse{Product: entity.Product{Name: "mesher"}, Plans: []entity.Plan{_proEntity}})
	assert.JSONEq(t, `{"product":"mesher","plans":[`+_proJSON+`]}`, string(got))
	got = FromListPlansResponseEntityToHTTPResponse(&entity.ListPlansResponse{Product: entity.Product{Name: "mesher"}})
	assert.JSONEq(t, `{"product":"mesher","plans":[]}`, string(got))
}

func TestFromHTTPRequestToSavePlanRequestEntity(t *testing.T) {
	read := func(route, target, body string) *entity.SavePlanRequest {
		var got *entity.SavePlanRequest
		run(t, route, httptest.NewRequest(http.MethodGet, target, strings.NewReader(body)), func(c fiber.Ctx) {
			got = FromHTTPRequestToSavePlanRequestEntity(c)
		})
		return got
	}
	route := "/products/:product/plans/:plan"
	assert.Equal(t, &entity.SavePlanRequest{ProductName: "mesher", Name: "pro", Limits: _proEntity.Limits},
		read(route, "/products/mesher/plans/pro", `{"limits":[{"scope":"user","window":"session","unit":"hour","count":5,"credits":10}]}`))
	assert.Equal(t, &entity.SavePlanRequest{ProductName: "mesher", Name: "ultra", Limits: []entity.PlanLimit{}},
		read(route, "/products/mesher/plans/ultra", `{"limits":[]}`), "no limits is unlimited")
	assert.Nil(t, read(route, "/products/mesher/plans/pro", `{}`), "limits are required")
	assert.Nil(t, read(route, "/products/mesher/plans/pro", `nope`))
	assert.Nil(t, read("/products/:product/plans", "/products/mesher/plans", `{"limits":[]}`))
}

func TestFromSavePlanResponseEntityToHTTPResponse(t *testing.T) {
	got := FromSavePlanResponseEntityToHTTPResponse(&entity.SavePlanResponse{Product: entity.Product{Name: "mesher"}, Plan: _proEntity})
	assert.JSONEq(t, `{"product":"mesher",`+strings.TrimPrefix(_proJSON, "{"), string(got))
}

func TestFromHTTPRequestToDeletePlanRequestEntity(t *testing.T) {
	read := func(route, target string) *entity.DeletePlanRequest {
		var got *entity.DeletePlanRequest
		run(t, route, httptest.NewRequest(http.MethodGet, target, nil), func(c fiber.Ctx) {
			got = FromHTTPRequestToDeletePlanRequestEntity(c)
		})
		return got
	}
	assert.Equal(t, &entity.DeletePlanRequest{ProductName: "mesher", Name: "pro"}, read("/products/:product/plans/:plan", "/products/mesher/plans/pro"))
	assert.Nil(t, read("/products/:product/plans", "/products/mesher/plans"))
}

func TestFromHTTPRequestToCreateGrantRequestEntity(t *testing.T) {
	read := func(body string) *entity.CreateGrantRequest {
		var got *entity.CreateGrantRequest
		run(t, "/grants", httptest.NewRequest(http.MethodGet, "/grants", strings.NewReader(body)), func(c fiber.Ctx) {
			got = FromHTTPRequestToCreateGrantRequestEntity(c)
		})
		return got
	}
	assert.Equal(t, &entity.CreateGrantRequest{RequestID: "g1", ProductName: "mesher", OrgID: "o1", UserID: "u1", Credits: 100},
		read(`{"requestId":"g1","product":"mesher","org":"o1","user":"u1","credits":100}`))
	assert.Nil(t, read(`{"org":"o1","user":"u1","credits":100}`), "product is required")
	assert.Nil(t, read(`nope`))
}

func TestFromCreateGrantResponseEntityToHTTPResponse(t *testing.T) {
	at := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	got := FromCreateGrantResponseEntityToHTTPResponse(&entity.CreateGrantResponse{
		Product: entity.Product{Name: "mesher"},
		Bucket: entity.CreditBucket{
			ID: 42, OrgID: "o1", UserID: "u1", Amount: 100, Remaining: 100,
			CreatedAt: at, ExpiresAt: time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC),
		},
		LedgerEntry: entity.LedgerEntry{RequestID: "g1", BalanceAfter: 150},
	})
	assert.JSONEq(t, `{"id":"`+FromIDToBase62(42)+`","requestId":"g1","product":"mesher","org":"o1","user":"u1","credits":100,"remaining":100,`+
		`"createdAt":"2026-11-21T12:00:00Z","expiresAt":"2026-12-22T00:00:00Z","balanceAfter":150}`, string(got))
}

func TestFromHTTPRequestToSetProductDefaultsRequestEntity(t *testing.T) {
	read := func(route, target, body string) *entity.SetProductDefaultsRequest {
		var got *entity.SetProductDefaultsRequest
		run(t, route, httptest.NewRequest(http.MethodGet, target, strings.NewReader(body)), func(c fiber.Ctx) {
			got = FromHTTPRequestToSetProductDefaultsRequestEntity(c)
		})
		return got
	}
	route := "/products/:product/defaults"
	assert.Equal(t, &entity.SetProductDefaultsRequest{ProductName: "mesher", Plan: "free"}, read(route, "/products/mesher/defaults", `{"plan":"free"}`))
	assert.Equal(t, &entity.SetProductDefaultsRequest{ProductName: "mesher"}, read(route, "/products/mesher/defaults", `{"plan":null}`))
	assert.Nil(t, read(route, "/products/mesher/defaults", `nope`))
	assert.Nil(t, read("/defaults", "/defaults", `{}`))
}

func TestFromSetProductDefaultsResponseEntityToHTTPResponse(t *testing.T) {
	got := FromSetProductDefaultsResponseEntityToHTTPResponse(&entity.SetProductDefaultsResponse{Product: entity.Product{Name: "mesher"}, Plan: "free"})
	assert.JSONEq(t, `{"product":"mesher","defaultPlan":"free"}`, string(got))
	got = FromSetProductDefaultsResponseEntityToHTTPResponse(&entity.SetProductDefaultsResponse{Product: entity.Product{Name: "mesher"}})
	assert.JSONEq(t, `{"product":"mesher","defaultPlan":null}`, string(got))
}

func TestFromHTTPRequestToListProductsRequestEntity(t *testing.T) {
	var got *entity.ListProductsRequest
	run(t, "/products", httptest.NewRequest(http.MethodGet, "/products", nil), func(c fiber.Ctx) {
		got = FromHTTPRequestToListProductsRequestEntity(c)
	})
	assert.Equal(t, &entity.ListProductsRequest{}, got)
}

func TestFromListProductsResponseEntityToHTTPResponse(t *testing.T) {
	at := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	pro := _proEntity
	pro.ID = 3
	got := FromListProductsResponseEntityToHTTPResponse(&entity.ListProductsResponse{Products: []entity.ProductWithKeys{
		{
			Product: entity.Product{Name: "mesher", Enabled: true, CreatedAt: at, DefaultPlanID: &pro.ID},
			APIKeys: []entity.ProductAPIKey{
				{ID: 2, Prefix: "tpk_new", CreatedAt: at},
				{ID: 1, Prefix: "tpk_old", CreatedAt: at, RevokedAt: &at},
			},
			Plans: []entity.Plan{{ID: 4, Name: "free", CreatedAt: _planAt, UpdatedAt: _planAt}, pro},
		},
		{Product: entity.Product{Name: "tmphost", CreatedAt: at}},
	}})
	assert.JSONEq(t, `{"products":[
		{"name":"mesher","enabled":true,"createdAt":"2026-11-21T12:00:00Z","defaultPlan":"pro","apiKeys":[
			{"id":"`+FromIDToBase62(2)+`","product":"mesher","prefix":"tpk_new","createdAt":"2026-11-21T12:00:00Z"},
			{"id":"`+FromIDToBase62(1)+`","product":"mesher","prefix":"tpk_old","createdAt":"2026-11-21T12:00:00Z","revokedAt":"2026-11-21T12:00:00Z"}],
			"plans":[{"name":"free","createdAt":"2026-11-30T12:00:00Z","updatedAt":"2026-11-30T12:00:00Z","limits":[]},`+_proJSON+`]},
		{"name":"tmphost","enabled":false,"createdAt":"2026-11-21T12:00:00Z","defaultPlan":null,"apiKeys":[],"plans":[]}]}`, string(got))
}

func TestFromHTTPRequestToListOrgUsageRequestEntity(t *testing.T) {
	read := func(route, target string) *entity.ListOrgUsageRequest {
		var got *entity.ListOrgUsageRequest
		run(t, route, httptest.NewRequest(http.MethodGet, target, nil), func(c fiber.Ctx) {
			got = FromHTTPRequestToListOrgUsageRequestEntity(c)
		})
		return got
	}
	assert.Equal(t, &entity.ListOrgUsageRequest{ProductName: "mesher"}, read("/products/:product/orgs", "/products/mesher/orgs"))
	assert.Nil(t, read("/orgs", "/orgs"))
}

func TestFromListOrgUsageResponseEntityToHTTPResponse(t *testing.T) {
	start, end := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	got := FromListOrgUsageResponseEntityToHTTPResponse(&entity.ListOrgUsageResponse{
		Product: entity.Product{Name: "mesher"},
		Orgs: []entity.OrgUsage{
			{OrgID: "o1", Plan: "team", Custom: true, Windows: []entity.WindowUsage{{
				Limit: entity.PlanLimit{Scope: "org", Window: "fixed", Unit: "month", Count: 1, Credits: 100}, Used: 7, Remaining: 93, StartedAt: &start, ResetsAt: &end,
			}}},
			{OrgID: "o2"},
		},
	})
	assert.JSONEq(t, `{"product":"mesher","orgs":[
		{"org":"o1","plan":"team","custom":true,"windows":[{"scope":"org","window":"fixed","unit":"month","count":1,"credits":100,
			"used":7,"remaining":93,"startedAt":"2026-11-01T00:00:00Z","resetsAt":"2026-12-01T00:00:00Z"}]},
		{"org":"o2","plan":null,"custom":false,"windows":[]}]}`, string(got))

	got = FromListOrgUsageResponseEntityToHTTPResponse(&entity.ListOrgUsageResponse{Product: entity.Product{Name: "mesher"}})
	assert.JSONEq(t, `{"product":"mesher","orgs":[]}`, string(got))
}

func TestFromHTTPRequestToListUserUsageRequestEntity(t *testing.T) {
	read := func(route, target string) *entity.ListUserUsageRequest {
		var got *entity.ListUserUsageRequest
		run(t, route, httptest.NewRequest(http.MethodGet, target, nil), func(c fiber.Ctx) {
			got = FromHTTPRequestToListUserUsageRequestEntity(c)
		})
		return got
	}
	route := "/products/:product/users"
	assert.Equal(t, &entity.ListUserUsageRequest{ProductName: "mesher", OrgID: "o1"}, read(route, "/products/mesher/users?org=o1"))
	assert.Equal(t, &entity.ListUserUsageRequest{ProductName: "mesher"}, read(route, "/products/mesher/users"))
	assert.Nil(t, read("/users", "/users"))
}

func TestFromListUserUsageResponseEntityToHTTPResponse(t *testing.T) {
	got := FromListUserUsageResponseEntityToHTTPResponse(&entity.ListUserUsageResponse{
		Product: entity.Product{Name: "mesher"},
		Users: []entity.UserUsage{{OrgID: "o1", UserID: "u1", Plan: "max", Custom: true, Grants: 5, Windows: []entity.WindowUsage{{
			Limit: entity.PlanLimit{Scope: "user", Window: "session", Unit: "hour", Count: 5, Credits: 10}, Remaining: 10,
		}}}},
		Truncated: true,
	})
	assert.JSONEq(t, `{"product":"mesher","truncated":true,"users":[
		{"org":"o1","user":"u1","plan":"max","custom":true,"grants":5,"windows":[{"scope":"user","window":"session","unit":"hour","count":5,"credits":10,
			"used":0,"remaining":10,"startedAt":null,"resetsAt":null}]}]}`, string(got))

	got = FromListUserUsageResponseEntityToHTTPResponse(&entity.ListUserUsageResponse{Product: entity.Product{Name: "mesher"}})
	assert.JSONEq(t, `{"product":"mesher","truncated":false,"users":[]}`, string(got))
}
