// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	creditadminctrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/creditadmin"
	mockcreditadmin "github.com/topupsh/topupsh-tracker/backend/internal/controller/creditadmin/mocks"
	setupctrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/setup"
	mocksetup "github.com/topupsh/topupsh-tracker/backend/internal/controller/setup/mocks"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
	mapper "github.com/topupsh/topupsh-tracker/backend/internal/mapper/api"
)

func newCreditAdminApp(t *testing.T) (*fiber.App, *mockcreditadmin.MockController, *mocksetup.MockController) {
	t.Helper()
	mc := gomock.NewController(t)
	credits := mockcreditadmin.NewMockController(mc)
	setup := mocksetup.NewMockController(mc)
	app := fiber.New()
	New(Params{Router: app, Setup: setup, CreditAdmin: credits})
	return app, credits, setup
}

// asRoot lets the next request through the root check.
func asRoot(setup *mocksetup.MockController) {
	setup.EXPECT().Authenticate(gomock.Any(), gomock.Any()).Return(nil)
}

func TestCreditAdmin_RequireRoot(t *testing.T) {
	app, _, setup := newCreditAdminApp(t)
	for _, rq := range []struct{ method, target string }{
		{http.MethodPut, "/api/v1/products/mesher/enabled"},
		{http.MethodPut, "/api/v1/orgs/o1/plan"},
		{http.MethodPut, "/api/v1/orgs/o1/users/u1/plan"},
		{http.MethodGet, "/api/v1/products/mesher/plans"},
		{http.MethodPut, "/api/v1/products/mesher/plans/pro"},
		{http.MethodDelete, "/api/v1/products/mesher/plans/pro"},
		{http.MethodPost, "/api/v1/grants"},
		{http.MethodGet, "/api/v1/products"},
		{http.MethodPut, "/api/v1/products/mesher/defaults"},
		{http.MethodGet, "/api/v1/products/mesher/orgs"},
		{http.MethodGet, "/api/v1/products/mesher/users"},
	} {
		res, _ := send(t, app, rq.method, rq.target, `{}`)
		assert.Equal(t, http.StatusUnauthorized, res.StatusCode, rq.target)
	}
	setup.EXPECT().Authenticate(gomock.Any(), gomock.Any()).Return(setupctrl.ErrUnauthorized)
	res, _ := send(t, app, http.MethodPost, "/api/v1/grants", `{}`, _rootCookie)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
}

func TestCreditAdmin_UpdateProductEnabled(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().SetProductEnabled(gomock.Any(), &entity.SetProductEnabledRequest{ProductName: "mesher", Enabled: true}).
			Return(&entity.SetProductEnabledResponse{Product: entity.Product{ID: 7, Name: "mesher", Enabled: true}}, nil)
		res, body := send(t, app, http.MethodPut, "/api/v1/products/mesher/enabled", `{"enabled":true}`, _rootCookie)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, fiber.MIMEApplicationJSON, res.Header.Get(fiber.HeaderContentType))
		assert.JSONEq(t, `{"name":"mesher","enabled":true}`, body)
	})
	t.Run("bad request", func(t *testing.T) {
		app, _, setup := newCreditAdminApp(t)
		asRoot(setup)
		res, _ := send(t, app, http.MethodPut, "/api/v1/products/mesher/enabled", `{}`, _rootCookie)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})
	t.Run("not found", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().SetProductEnabled(gomock.Any(), gomock.Any()).Return(nil, creditadminctrl.ErrProductNotFound)
		res, body := send(t, app, http.MethodPut, "/api/v1/products/nope/enabled", `{"enabled":false}`, _rootCookie)
		assert.Equal(t, http.StatusNotFound, res.StatusCode)
		assert.JSONEq(t, `{"error":"product not found"}`, body)
	})
	t.Run("server error", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().SetProductEnabled(gomock.Any(), gomock.Any()).Return(nil, errBoom)
		res, body := send(t, app, http.MethodPut, "/api/v1/products/mesher/enabled", `{"enabled":true}`, _rootCookie)
		assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
		assert.JSONEq(t, `{"error":"failed to update product"}`, body)
	})
}

func TestCreditAdmin_UpdatePlanAssignment(t *testing.T) {
	t.Run("org", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().AssignPlan(gomock.Any(), &entity.AssignPlanRequest{ProductName: "mesher", OrgID: "o1", Plan: "pro"}).
			Return(&entity.AssignPlanResponse{Product: entity.Product{Name: "mesher"}, OrgID: "o1", Plan: "pro"}, nil)
		res, body := send(t, app, http.MethodPut, "/api/v1/orgs/o1/plan", `{"product":"mesher","plan":"pro"}`, _rootCookie)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.JSONEq(t, `{"product":"mesher","org":"o1","plan":"pro"}`, body)
	})
	t.Run("user", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().AssignPlan(gomock.Any(), &entity.AssignPlanRequest{ProductName: "mesher", OrgID: "o1", UserID: "u1"}).
			Return(&entity.AssignPlanResponse{Product: entity.Product{Name: "mesher"}, OrgID: "o1", UserID: "u1"}, nil)
		res, body := send(t, app, http.MethodPut, "/api/v1/orgs/o1/users/u1/plan", `{"product":"mesher","plan":null}`, _rootCookie)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.JSONEq(t, `{"product":"mesher","org":"o1","user":"u1","plan":null}`, body)
	})
	t.Run("bad request", func(t *testing.T) {
		app, _, setup := newCreditAdminApp(t)
		asRoot(setup)
		res, _ := send(t, app, http.MethodPut, "/api/v1/orgs/o1/plan", `{"plan":"pro"}`, _rootCookie)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})
	for name, tc := range map[string]struct {
		err    error
		status int
		body   string
	}{
		"plan not found": {creditadminctrl.ErrPlanNotFound, http.StatusNotFound, `{"error":"plan not found"}`},
		"invalid user":   {creditadminctrl.ErrInvalidUser, http.StatusBadRequest, `{"error":"invalid user"}`},
		"server error":   {errBoom, http.StatusInternalServerError, `{"error":"failed to assign plan"}`},
	} {
		t.Run(name, func(t *testing.T) {
			app, credits, setup := newCreditAdminApp(t)
			asRoot(setup)
			credits.EXPECT().AssignPlan(gomock.Any(), gomock.Any()).Return(nil, tc.err)
			res, body := send(t, app, http.MethodPut, "/api/v1/orgs/o1/plan", `{"product":"mesher","plan":"nope"}`, _rootCookie)
			assert.Equal(t, tc.status, res.StatusCode)
			assert.JSONEq(t, tc.body, body)
		})
	}
}

func TestCreditAdmin_Plans(t *testing.T) {
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	pro := entity.Plan{Name: "pro", CreatedAt: at, UpdatedAt: at, Limits: []entity.PlanLimit{{Scope: "user", Window: "session", Unit: "hour", Count: 5, Credits: 10}}}
	proJSON := `{"name":"pro","createdAt":"2026-11-30T12:00:00Z","updatedAt":"2026-11-30T12:00:00Z",
		"limits":[{"scope":"user","window":"session","unit":"hour","count":5,"credits":10}]}`
	t.Run("list", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().ListPlans(gomock.Any(), &entity.ListPlansRequest{ProductName: "mesher"}).
			Return(&entity.ListPlansResponse{Product: entity.Product{Name: "mesher"}, Plans: []entity.Plan{pro}}, nil)
		res, body := send(t, app, http.MethodGet, "/api/v1/products/mesher/plans", ``, _rootCookie)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.JSONEq(t, `{"product":"mesher","plans":[`+proJSON+`]}`, body)
	})
	t.Run("list error", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().ListPlans(gomock.Any(), gomock.Any()).Return(nil, creditadminctrl.ErrProductNotFound)
		res, _ := send(t, app, http.MethodGet, "/api/v1/products/nope/plans", ``, _rootCookie)
		assert.Equal(t, http.StatusNotFound, res.StatusCode)
	})
	t.Run("save", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().SavePlan(gomock.Any(), &entity.SavePlanRequest{ProductName: "mesher", Name: "pro", Limits: pro.Limits}).
			Return(&entity.SavePlanResponse{Product: entity.Product{Name: "mesher"}, Plan: pro}, nil)
		res, body := send(t, app, http.MethodPut, "/api/v1/products/mesher/plans/pro",
			`{"limits":[{"scope":"user","window":"session","unit":"hour","count":5,"credits":10}]}`, _rootCookie)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.JSONEq(t, `{"product":"mesher",`+proJSON[1:], body)
	})
	t.Run("save bad request", func(t *testing.T) {
		app, _, setup := newCreditAdminApp(t)
		asRoot(setup)
		res, _ := send(t, app, http.MethodPut, "/api/v1/products/mesher/plans/pro", `{}`, _rootCookie)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})
	for name, tc := range map[string]struct {
		err    error
		status int
	}{
		"invalid plan":    {creditadminctrl.ErrInvalidPlan, http.StatusBadRequest},
		"invalid limit":   {creditadminctrl.ErrInvalidLimit, http.StatusBadRequest},
		"duplicate limit": {creditadminctrl.ErrDuplicateLimit, http.StatusBadRequest},
		"server error":    {errBoom, http.StatusInternalServerError},
	} {
		t.Run("save "+name, func(t *testing.T) {
			app, credits, setup := newCreditAdminApp(t)
			asRoot(setup)
			credits.EXPECT().SavePlan(gomock.Any(), gomock.Any()).Return(nil, tc.err)
			res, _ := send(t, app, http.MethodPut, "/api/v1/products/mesher/plans/pro", `{"limits":[]}`, _rootCookie)
			assert.Equal(t, tc.status, res.StatusCode)
		})
	}
	for name, tc := range map[string]struct {
		err    error
		status int
	}{
		"deleted":   {nil, http.StatusNoContent},
		"in use":    {creditadminctrl.ErrPlanInUse, http.StatusConflict},
		"not found": {creditadminctrl.ErrPlanNotFound, http.StatusNotFound},
		"error":     {errBoom, http.StatusInternalServerError},
	} {
		t.Run("delete "+name, func(t *testing.T) {
			app, credits, setup := newCreditAdminApp(t)
			asRoot(setup)
			credits.EXPECT().DeletePlan(gomock.Any(), &entity.DeletePlanRequest{ProductName: "mesher", Name: "pro"}).Return(&entity.DeletePlanResponse{}, tc.err)
			res, _ := send(t, app, http.MethodDelete, "/api/v1/products/mesher/plans/pro", ``, _rootCookie)
			assert.Equal(t, tc.status, res.StatusCode)
		})
	}
}

func TestCreditAdmin_CreateGrant(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().CreateGrant(gomock.Any(), &entity.CreateGrantRequest{RequestID: "g1", ProductName: "mesher", OrgID: "o1", UserID: "u1", Credits: 100}).
			Return(&entity.CreateGrantResponse{
				Product: entity.Product{Name: "mesher"},
				Bucket: entity.CreditBucket{
					ID: 42, OrgID: "o1", UserID: "u1", Amount: 100, Remaining: 100,
					CreatedAt: time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC),
					ExpiresAt: time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC),
				},
				LedgerEntry: entity.LedgerEntry{RequestID: "g1", BalanceAfter: 100},
			}, nil)
		res, body := send(t, app, http.MethodPost, "/api/v1/grants", `{"requestId":"g1","product":"mesher","org":"o1","user":"u1","credits":100}`, _rootCookie)
		assert.Equal(t, http.StatusCreated, res.StatusCode)
		assert.JSONEq(t, `{"id":"`+mapper.FromIDToBase62(42)+`","requestId":"g1","product":"mesher","org":"o1","user":"u1","credits":100,"remaining":100,`+
			`"createdAt":"2026-11-21T12:00:00Z","expiresAt":"2026-12-22T00:00:00Z","balanceAfter":100}`, body)
	})
	t.Run("bad request", func(t *testing.T) {
		app, _, setup := newCreditAdminApp(t)
		asRoot(setup)
		res, _ := send(t, app, http.MethodPost, "/api/v1/grants", `nope`, _rootCookie)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})
	t.Run("invalid", func(t *testing.T) {
		for _, err := range []error{creditadminctrl.ErrInvalidOrg, creditadminctrl.ErrInvalidUser, creditadminctrl.ErrInvalidCredits, creditadminctrl.ErrInvalidRequestID} {
			app, credits, setup := newCreditAdminApp(t)
			asRoot(setup)
			credits.EXPECT().CreateGrant(gomock.Any(), gomock.Any()).Return(nil, err)
			res, body := send(t, app, http.MethodPost, "/api/v1/grants", `{"product":"mesher"}`, _rootCookie)
			assert.Equal(t, http.StatusBadRequest, res.StatusCode)
			assert.JSONEq(t, `{"error":"`+err.Error()+`"}`, body)
		}
	})
	t.Run("conflict", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().CreateGrant(gomock.Any(), gomock.Any()).Return(nil, creditadminctrl.ErrRequestConflict)
		res, _ := send(t, app, http.MethodPost, "/api/v1/grants", `{"product":"mesher"}`, _rootCookie)
		assert.Equal(t, http.StatusConflict, res.StatusCode)
	})
	t.Run("server error", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().CreateGrant(gomock.Any(), gomock.Any()).Return(nil, errBoom)
		res, body := send(t, app, http.MethodPost, "/api/v1/grants", `{"product":"mesher"}`, _rootCookie)
		assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
		assert.JSONEq(t, `{"error":"failed to create grant"}`, body)
	})
}

func TestCreditAdmin_UpdateProductDefaults(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().SetProductDefaults(gomock.Any(), &entity.SetProductDefaultsRequest{ProductName: "mesher", Plan: "free"}).
			Return(&entity.SetProductDefaultsResponse{Product: entity.Product{Name: "mesher"}, Plan: "free"}, nil)
		res, body := send(t, app, http.MethodPut, "/api/v1/products/mesher/defaults", `{"plan":"free"}`, _rootCookie)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.JSONEq(t, `{"product":"mesher","defaultPlan":"free"}`, body)
	})
	t.Run("bad request", func(t *testing.T) {
		app, _, setup := newCreditAdminApp(t)
		asRoot(setup)
		res, _ := send(t, app, http.MethodPut, "/api/v1/products/mesher/defaults", `nope`, _rootCookie)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})
	t.Run("plan not found", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().SetProductDefaults(gomock.Any(), gomock.Any()).Return(nil, creditadminctrl.ErrPlanNotFound)
		res, _ := send(t, app, http.MethodPut, "/api/v1/products/mesher/defaults", `{"plan":"nope"}`, _rootCookie)
		assert.Equal(t, http.StatusNotFound, res.StatusCode)
	})
	t.Run("server error", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().SetProductDefaults(gomock.Any(), gomock.Any()).Return(nil, errBoom)
		res, body := send(t, app, http.MethodPut, "/api/v1/products/mesher/defaults", `{}`, _rootCookie)
		assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
		assert.JSONEq(t, `{"error":"failed to update defaults"}`, body)
	})
}

func TestCreditAdmin_ListProducts(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		at := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
		credits.EXPECT().ListProducts(gomock.Any(), &entity.ListProductsRequest{}).Return(&entity.ListProductsResponse{
			Products: []entity.ProductWithKeys{{
				Product: entity.Product{Name: "mesher", Enabled: true, CreatedAt: at},
				APIKeys: []entity.ProductAPIKey{{ID: 1, Prefix: "tpk_abcd", CreatedAt: at, RevokedAt: &at}},
			}},
		}, nil)
		res, body := send(t, app, http.MethodGet, "/api/v1/products", ``, _rootCookie)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.JSONEq(t, `{"products":[{"name":"mesher","enabled":true,"defaultPlan":null,"plans":[],
			"createdAt":"2026-11-21T12:00:00Z","apiKeys":[{"id":"`+mapper.FromIDToBase62(1)+`","product":"mesher","prefix":"tpk_abcd",
			"createdAt":"2026-11-21T12:00:00Z","revokedAt":"2026-11-21T12:00:00Z"}]}]}`, body)
	})
	t.Run("server error", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().ListProducts(gomock.Any(), gomock.Any()).Return(nil, errBoom)
		res, body := send(t, app, http.MethodGet, "/api/v1/products", ``, _rootCookie)
		assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
		assert.JSONEq(t, `{"error":"failed to list products"}`, body)
	})
}

func TestCreditAdmin_ListOrgUsage(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().ListOrgUsage(gomock.Any(), &entity.ListOrgUsageRequest{ProductName: "mesher"}).Return(&entity.ListOrgUsageResponse{
			Product: entity.Product{Name: "mesher"},
			Orgs:    []entity.OrgUsage{{OrgID: "o1", Plan: "team", Custom: true}},
		}, nil)
		res, body := send(t, app, http.MethodGet, "/api/v1/products/mesher/orgs", ``, _rootCookie)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.JSONEq(t, `{"product":"mesher","orgs":[{"org":"o1","plan":"team","custom":true,"windows":[]}]}`, body)
	})
	t.Run("not found", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().ListOrgUsage(gomock.Any(), gomock.Any()).Return(nil, creditadminctrl.ErrProductNotFound)
		res, _ := send(t, app, http.MethodGet, "/api/v1/products/nope/orgs", ``, _rootCookie)
		assert.Equal(t, http.StatusNotFound, res.StatusCode)
	})
	t.Run("server error", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().ListOrgUsage(gomock.Any(), gomock.Any()).Return(nil, errBoom)
		res, body := send(t, app, http.MethodGet, "/api/v1/products/mesher/orgs", ``, _rootCookie)
		assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
		assert.JSONEq(t, `{"error":"failed to list orgs"}`, body)
	})
}

func TestCreditAdmin_ListUserUsage(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().ListUserUsage(gomock.Any(), &entity.ListUserUsageRequest{ProductName: "mesher", OrgID: "o1"}).Return(&entity.ListUserUsageResponse{
			Product:   entity.Product{Name: "mesher"},
			Users:     []entity.UserUsage{{OrgID: "o1", UserID: "u1", Plan: "pro", Grants: 5}},
			Truncated: true,
		}, nil)
		res, body := send(t, app, http.MethodGet, "/api/v1/products/mesher/users?org=o1", ``, _rootCookie)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.JSONEq(t, `{"product":"mesher","truncated":true,"users":[{"org":"o1","user":"u1","plan":"pro","custom":false,"windows":[],"grants":5}]}`, body)
	})
	t.Run("invalid org", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().ListUserUsage(gomock.Any(), gomock.Any()).Return(nil, creditadminctrl.ErrInvalidOrg)
		res, _ := send(t, app, http.MethodGet, "/api/v1/products/mesher/users", ``, _rootCookie)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})
	t.Run("server error", func(t *testing.T) {
		app, credits, setup := newCreditAdminApp(t)
		asRoot(setup)
		credits.EXPECT().ListUserUsage(gomock.Any(), gomock.Any()).Return(nil, errBoom)
		res, body := send(t, app, http.MethodGet, "/api/v1/products/mesher/users", ``, _rootCookie)
		assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
		assert.JSONEq(t, `{"error":"failed to list users"}`, body)
	})
}

func TestCreditAdmin_NilRequests(t *testing.T) {
	// The router never calls these without a product name; mounted bare,
	// the handlers refuse the request.
	h := &CreditAdmin{}
	app := fiber.New()
	app.Get("/orgs", h.ListOrgUsage)
	app.Get("/users", h.ListUserUsage)
	app.Get("/plans", h.ListPlans)
	app.Get("/plan", h.DeletePlan)
	for _, target := range []string{"/orgs", "/users", "/plans", "/plan"} {
		res, _ := send(t, app, http.MethodGet, target, ``)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode, target)
	}
}
