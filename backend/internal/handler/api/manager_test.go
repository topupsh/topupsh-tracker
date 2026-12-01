// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	creditadminctrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/creditadmin"
	mockcreditadmin "github.com/topupsh/topupsh-tracker/backend/internal/controller/creditadmin/mocks"
	productkeyctrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/productkey"
	mockproductkey "github.com/topupsh/topupsh-tracker/backend/internal/controller/productkey/mocks"
	mocksetup "github.com/topupsh/topupsh-tracker/backend/internal/controller/setup/mocks"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
)

// newManagerApp returns the API with the product key "tpk_x" for product 7
// (mesher); any other key is invalid.
func newManagerApp(t *testing.T) (*fiber.App, *mockcreditadmin.MockController, *mocksetup.MockController) {
	t.Helper()
	mc := gomock.NewController(t)
	credits := mockcreditadmin.NewMockController(mc)
	setup := mocksetup.NewMockController(mc)
	keys := mockproductkey.NewMockController(mc)
	keys.EXPECT().AuthenticateProduct(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ any, rq *entity.AuthenticateProductRequest) (*entity.AuthenticateProductResponse, error) {
			if rq.Key != "tpk_x" {
				return nil, productkeyctrl.ErrInvalidKey
			}
			return &entity.AuthenticateProductResponse{Product: entity.Product{ID: 7, Name: "mesher"}}, nil
		}).AnyTimes()
	app := fiber.New()
	New(Params{Router: app, Setup: setup, CreditAdmin: credits, ProductKeys: keys})
	return app, credits, setup
}

// sendBearer sends body to target with "Authorization: Bearer token".
func sendBearer(t *testing.T, app *fiber.App, method, target, token, body string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	req.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	res, err := app.Test(req)
	require.NoError(t, err)
	b, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res, string(b)
}

func TestManager_ProductKey(t *testing.T) {
	t.Run("manages its own product", func(t *testing.T) {
		app, credits, _ := newManagerApp(t)
		gomock.InOrder(
			credits.EXPECT().ListPlans(gomock.Any(), &entity.ListPlansRequest{ProductName: "mesher", CallerProductID: 7}).
				Return(&entity.ListPlansResponse{Product: entity.Product{Name: "mesher"}}, nil),
			credits.EXPECT().SavePlan(gomock.Any(), &entity.SavePlanRequest{ProductName: "mesher", CallerProductID: 7, Name: "pro", Limits: []entity.PlanLimit{}}).
				Return(&entity.SavePlanResponse{Product: entity.Product{Name: "mesher"}, Plan: entity.Plan{Name: "pro"}}, nil),
			credits.EXPECT().DeletePlan(gomock.Any(), &entity.DeletePlanRequest{ProductName: "mesher", CallerProductID: 7, Name: "pro"}).
				Return(&entity.DeletePlanResponse{}, nil),
			credits.EXPECT().SetProductDefaults(gomock.Any(), &entity.SetProductDefaultsRequest{ProductName: "mesher", CallerProductID: 7, Plan: "pro"}).
				Return(&entity.SetProductDefaultsResponse{Product: entity.Product{Name: "mesher"}, Plan: "pro"}, nil),
			credits.EXPECT().AssignPlan(gomock.Any(), &entity.AssignPlanRequest{ProductName: "mesher", CallerProductID: 7, OrgID: "o1", Plan: "pro"}).
				Return(&entity.AssignPlanResponse{Product: entity.Product{Name: "mesher"}, OrgID: "o1", Plan: "pro"}, nil),
			credits.EXPECT().AssignPlan(gomock.Any(), &entity.AssignPlanRequest{ProductName: "mesher", CallerProductID: 7, OrgID: "o1", UserID: "u1", Plan: "pro"}).
				Return(&entity.AssignPlanResponse{Product: entity.Product{Name: "mesher"}, OrgID: "o1", UserID: "u1", Plan: "pro"}, nil),
			credits.EXPECT().CreateGrant(gomock.Any(), &entity.CreateGrantRequest{ProductName: "mesher", CallerProductID: 7, OrgID: "o1", UserID: "u1", Credits: 5}).
				Return(&entity.CreateGrantResponse{Product: entity.Product{Name: "mesher"}}, nil),
		)
		for _, rq := range []struct {
			method, target, body string
			status               int
		}{
			{http.MethodGet, "/api/v1/products/mesher/plans", ``, http.StatusOK},
			{http.MethodPut, "/api/v1/products/mesher/plans/pro", `{"limits":[]}`, http.StatusOK},
			{http.MethodDelete, "/api/v1/products/mesher/plans/pro", ``, http.StatusNoContent},
			{http.MethodPut, "/api/v1/products/mesher/defaults", `{"plan":"pro"}`, http.StatusOK},
			{http.MethodPut, "/api/v1/orgs/o1/plan", `{"product":"mesher","plan":"pro"}`, http.StatusOK},
			{http.MethodPut, "/api/v1/orgs/o1/users/u1/plan", `{"product":"mesher","plan":"pro"}`, http.StatusOK},
			{http.MethodPost, "/api/v1/grants", `{"product":"mesher","org":"o1","user":"u1","credits":5}`, http.StatusCreated},
		} {
			res, _ := sendBearer(t, app, rq.method, rq.target, "tpk_x", rq.body)
			assert.Equal(t, rq.status, res.StatusCode, rq.method+" "+rq.target)
		}
	})
	t.Run("another product is forbidden", func(t *testing.T) {
		app, credits, _ := newManagerApp(t)
		credits.EXPECT().ListPlans(gomock.Any(), &entity.ListPlansRequest{ProductName: "tmphost", CallerProductID: 7}).
			Return(nil, creditadminctrl.ErrForbidden)
		res, body := sendBearer(t, app, http.MethodGet, "/api/v1/products/tmphost/plans", "tpk_x", ``)
		assert.Equal(t, http.StatusForbidden, res.StatusCode)
		assert.JSONEq(t, `{"error":"forbidden"}`, body)
	})
	t.Run("root-only routes refuse the key", func(t *testing.T) {
		app, _, _ := newManagerApp(t)
		for _, rq := range []struct{ method, target string }{
			{http.MethodPut, "/api/v1/products/mesher/enabled"},
			{http.MethodGet, "/api/v1/products"},
			{http.MethodPost, "/api/v1/products/mesher/keys"},
			{http.MethodGet, "/api/v1/products/mesher/orgs"},
			{http.MethodGet, "/api/v1/products/mesher/users"},
		} {
			res, _ := sendBearer(t, app, rq.method, rq.target, "tpk_x", `{}`)
			assert.Equal(t, http.StatusUnauthorized, res.StatusCode, rq.target)
		}
	})
	t.Run("invalid key", func(t *testing.T) {
		app, _, _ := newManagerApp(t)
		res, _ := sendBearer(t, app, http.MethodGet, "/api/v1/products/mesher/plans", "tpk_bad", ``)
		assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
	})
	t.Run("view token is not enough", func(t *testing.T) {
		app, _, _ := newManagerApp(t)
		res, _ := sendBearer(t, app, http.MethodPost, "/api/v1/grants", "view", `{}`)
		assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
	})
	t.Run("root still manages any product", func(t *testing.T) {
		app, credits, setup := newManagerApp(t)
		asRoot(setup)
		credits.EXPECT().ListPlans(gomock.Any(), &entity.ListPlansRequest{ProductName: "tmphost"}).
			Return(&entity.ListPlansResponse{Product: entity.Product{Name: "tmphost"}}, nil)
		res, _ := send(t, app, http.MethodGet, "/api/v1/products/tmphost/plans", ``, _rootCookie)
		assert.Equal(t, http.StatusOK, res.StatusCode)
	})
}
