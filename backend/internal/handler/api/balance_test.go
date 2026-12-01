// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	balancectrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/balance"
	mockbalance "github.com/topupsh/topupsh-tracker/backend/internal/controller/balance/mocks"
	productkeyctrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/productkey"
	mockproductkey "github.com/topupsh/topupsh-tracker/backend/internal/controller/productkey/mocks"
	setupctrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/setup"
	mocksetup "github.com/topupsh/topupsh-tracker/backend/internal/controller/setup/mocks"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
)

var _viewer = entity.Viewer{ProductID: 7, OrgID: "o1", UserID: "u1"}

// newBalanceApp returns the API with the product key "tpk_x" for product 7,
// the view token "view" for _viewer and the root cookie _rootCookie.
func newBalanceApp(t *testing.T) (*fiber.App, *mockbalance.MockController) {
	t.Helper()
	mc := gomock.NewController(t)
	balances := mockbalance.NewMockController(mc)
	keys := mockproductkey.NewMockController(mc)
	keys.EXPECT().AuthenticateProduct(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ any, rq *entity.AuthenticateProductRequest) (*entity.AuthenticateProductResponse, error) {
			if rq.Key != "tpk_x" {
				return nil, productkeyctrl.ErrInvalidKey
			}
			return &entity.AuthenticateProductResponse{Product: entity.Product{ID: 7, Name: "mesher"}}, nil
		}).AnyTimes()
	balances.EXPECT().AuthenticateViewer(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ any, rq *entity.AuthenticateViewerRequest) (*entity.AuthenticateViewerResponse, error) {
			if rq.Token != "view" {
				return nil, balancectrl.ErrInvalidToken
			}
			return &entity.AuthenticateViewerResponse{Viewer: _viewer}, nil
		}).AnyTimes()
	setup := mocksetup.NewMockController(mc)
	setup.EXPECT().Authenticate(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ any, rq *entity.AuthenticateRootRequest) error {
			if rq.SessionToken != _rootCookie.Value {
				return setupctrl.ErrUnauthorized
			}
			return nil
		}).AnyTimes()
	app := fiber.New()
	New(Params{Router: app, ProductKeys: keys, Setup: setup, Balances: balances})
	return app, balances
}

// read sends a GET with the bearer credential, if any, and the cookies.
func read(t *testing.T, app *fiber.App, target, bearer string, cookies ...*http.Cookie) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if bearer != "" {
		req.Header.Set(fiber.HeaderAuthorization, "Bearer "+bearer)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := app.Test(req)
	require.NoError(t, err)
	b, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res, string(b)
}

func TestAuthenticateReader(t *testing.T) {
	for _, target := range []string{"/api/v1/balances", "/api/v1/ledger"} {
		app, _ := newBalanceApp(t)
		for name, tc := range map[string]struct {
			bearer  string
			cookies []*http.Cookie
		}{
			"nothing":        {},
			"bad key":        {bearer: "tpk_bad"},
			"bad view token": {bearer: "nope"},
			"bad root":       {cookies: []*http.Cookie{{Name: _rootCookie.Name, Value: "x"}}},
		} {
			res, _ := read(t, app, target, tc.bearer, tc.cookies...)
			assert.Equal(t, http.StatusUnauthorized, res.StatusCode, "%s %s", target, name)
		}
	}
}

func TestBalance_Get(t *testing.T) {
	month := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	renews := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	eleven := int64(11)
	balance := &entity.GetBalanceResponse{Balance: entity.Balance{
		Product: entity.Product{ID: 7, Name: "mesher", Enabled: true}, OrgID: "o1", UserID: "u1",
		Credits: 6, Available: &eleven, Plan: "pro",
		Windows: []entity.WindowUsage{{
			Limit: entity.PlanLimit{Scope: "user", Window: "fixed", Unit: "month", Count: 1, Credits: 10},
			Used:  5, Remaining: 5, StartedAt: &month, ResetsAt: &renews,
		}},
		Grants: []entity.CreditBucket{{ID: 64, Amount: 7, Remaining: 6, CreatedAt: month, ExpiresAt: renews}},
	}}
	want := `{"product":"mesher","org":"o1","user":"u1","limited":true,"balance":6,"available":11,"plan":"pro",
		"windows":[{"scope":"user","window":"fixed","unit":"month","count":1,"credits":10,"used":5,"remaining":5,
			"startedAt":"2026-11-01T00:00:00Z","resetsAt":"2026-12-01T00:00:00Z"}],
		"grants":[{"id":"00000000012","credits":7,"remaining":6,"createdAt":"2026-11-01T00:00:00Z","expiresAt":"2026-12-01T00:00:00Z"}]}`

	for name, tc := range map[string]struct {
		target  string
		bearer  string
		cookies []*http.Cookie
		rq      entity.GetBalanceRequest
	}{
		"product key": {
			target: "/api/v1/balances?org=o1&user=u1", bearer: "tpk_x",
			rq: entity.GetBalanceRequest{Reader: entity.Reader{ProductID: 7}, OrgID: "o1", UserID: "u1"},
		},
		"view token": {
			target: "/api/v1/balances", bearer: "view",
			rq: entity.GetBalanceRequest{Reader: entity.Reader{Viewer: &_viewer}},
		},
		"root": {
			target: "/api/v1/balances?product=mesher&org=o1&user=u1", cookies: []*http.Cookie{_rootCookie},
			rq: entity.GetBalanceRequest{Reader: entity.Reader{Root: true}, ProductName: "mesher", OrgID: "o1", UserID: "u1"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			app, balances := newBalanceApp(t)
			balances.EXPECT().GetBalance(gomock.Any(), &tc.rq).Return(balance, nil)
			res, body := read(t, app, tc.target, tc.bearer, tc.cookies...)
			assert.Equal(t, http.StatusOK, res.StatusCode)
			assert.Equal(t, fiber.MIMEApplicationJSON, res.Header.Get(fiber.HeaderContentType))
			assert.JSONEq(t, want, body)
		})
	}

	for err, status := range map[error]int{
		balancectrl.ErrForbidden:       http.StatusForbidden,
		balancectrl.ErrProductNotFound: http.StatusNotFound,
		balancectrl.ErrViewerFilter:    http.StatusBadRequest,
		balancectrl.ErrProductRequired: http.StatusBadRequest,
		balancectrl.ErrInvalidOrg:      http.StatusBadRequest,
		balancectrl.ErrInvalidUser:     http.StatusBadRequest,
		balancectrl.ErrInvalidLimit:    http.StatusBadRequest,
		errors.New("boom"):             http.StatusInternalServerError,
	} {
		app, balances := newBalanceApp(t)
		balances.EXPECT().GetBalance(gomock.Any(), gomock.Any()).Return(nil, err)
		res, body := read(t, app, "/api/v1/balances?org=o1&user=u1", "tpk_x")
		assert.Equal(t, status, res.StatusCode, err.Error())
		if status == http.StatusInternalServerError {
			assert.JSONEq(t, `{"error":"failed to read balance"}`, body)
		} else {
			assert.JSONEq(t, `{"error":"`+err.Error()+`"}`, body)
		}
	}
}

func TestBalance_ListLedgerEntries(t *testing.T) {
	at := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	t.Run("ok", func(t *testing.T) {
		app, balances := newBalanceApp(t)
		balances.EXPECT().ListLedgerEntries(gomock.Any(), &entity.ListLedgerEntriesRequest{
			Reader: entity.Reader{ProductID: 7}, OrgID: "o1", UserID: "u1", Cursor: 62, Limit: 1,
		}).Return(&entity.ListLedgerEntriesResponse{
			Entries: []entity.LedgerEntry{{
				ID: 9, ProductName: "mesher", OrgID: "o1", UserID: "u1", Kind: entity.LedgerKindSpend,
				Amount: -1, BalanceAfter: 4, Actor: entity.ActorKindProduct, Operation: "tool", CreatedAt: at,
			}},
			NextCursor: 9,
		}, nil)
		res, body := read(t, app, "/api/v1/ledger?org=o1&user=u1&cursor=10&limit=1", "tpk_x")
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.JSONEq(t, `{"entries":[{"id":"00000000009","product":"mesher","org":"o1","user":"u1","kind":"spend",
			"amount":-1,"balanceAfter":4,"actor":"mesher","operation":"tool","createdAt":"2026-11-21T12:00:00Z"}],
			"nextCursor":"00000000009"}`, body)
	})
	t.Run("view token", func(t *testing.T) {
		app, balances := newBalanceApp(t)
		balances.EXPECT().ListLedgerEntries(gomock.Any(), &entity.ListLedgerEntriesRequest{Reader: entity.Reader{Viewer: &_viewer}}).
			Return(&entity.ListLedgerEntriesResponse{Entries: []entity.LedgerEntry{}}, nil)
		res, body := read(t, app, "/api/v1/ledger", "view")
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.JSONEq(t, `{"entries":[]}`, body)
	})
	t.Run("bad cursor", func(t *testing.T) {
		app, _ := newBalanceApp(t)
		res, _ := read(t, app, "/api/v1/ledger?limit=x", "tpk_x")
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})
	t.Run("controller error", func(t *testing.T) {
		app, balances := newBalanceApp(t)
		balances.EXPECT().ListLedgerEntries(gomock.Any(), gomock.Any()).Return(nil, errors.New("boom"))
		res, body := read(t, app, "/api/v1/ledger", "", _rootCookie)
		assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
		assert.JSONEq(t, `{"error":"failed to read ledger"}`, body)
	})
}

func TestBalance_CreateViewToken(t *testing.T) {
	exp := time.Date(2026, 11, 21, 13, 0, 0, 0, time.UTC)
	t.Run("ok", func(t *testing.T) {
		app, balances := newBalanceApp(t)
		balances.EXPECT().CreateViewToken(gomock.Any(), &entity.CreateViewTokenRequest{ProductID: 7, OrgID: "o1", UserID: "u1"}).
			Return(&entity.CreateViewTokenResponse{Token: "tok", ExpiresAt: exp}, nil)
		res, body := sendAsProduct(t, app, "/api/v1/view-tokens", "tpk_x", `{"org":"o1","user":"u1"}`)
		assert.Equal(t, http.StatusCreated, res.StatusCode)
		assert.JSONEq(t, `{"token":"tok","expiresAt":"2026-11-21T13:00:00Z"}`, body)
	})
	t.Run("needs a product key", func(t *testing.T) {
		app, _ := newBalanceApp(t)
		res, _ := sendAsProduct(t, app, "/api/v1/view-tokens", "view", `{"org":"o1","user":"u1"}`)
		assert.Equal(t, http.StatusUnauthorized, res.StatusCode, "a view token can't mint view tokens")
	})
	t.Run("bad request", func(t *testing.T) {
		app, _ := newBalanceApp(t)
		res, _ := sendAsProduct(t, app, "/api/v1/view-tokens", "tpk_x", `nope`)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})
	t.Run("invalid", func(t *testing.T) {
		app, balances := newBalanceApp(t)
		balances.EXPECT().CreateViewToken(gomock.Any(), gomock.Any()).Return(nil, balancectrl.ErrInvalidOrg)
		res, body := sendAsProduct(t, app, "/api/v1/view-tokens", "tpk_x", `{"user":"u1"}`)
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
		assert.JSONEq(t, `{"error":"invalid org"}`, body)
	})
}

func TestBalance_GetWithoutReader(t *testing.T) {
	app := fiber.New()
	app.Get("/balances", (&Balance{}).Get)
	res, _ := read(t, app, "/balances", "")
	assert.Equal(t, http.StatusBadRequest, res.StatusCode, "routes always authenticate a reader first")
}
