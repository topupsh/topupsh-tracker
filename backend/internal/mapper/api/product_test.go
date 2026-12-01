// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
)

func TestFromHTTPRequestToCreateProductAPIKeyRequestEntity(t *testing.T) {
	var got *entity.CreateProductAPIKeyRequest
	run(t, "/products/:product/keys", httptest.NewRequest(http.MethodGet, "/products/mesher/keys", nil), func(c fiber.Ctx) {
		got = FromHTTPRequestToCreateProductAPIKeyRequestEntity(c)
	})
	assert.Equal(t, &entity.CreateProductAPIKeyRequest{ProductName: "mesher"}, got)

	run(t, "/keys", httptest.NewRequest(http.MethodGet, "/keys", nil), func(c fiber.Ctx) {
		got = FromHTTPRequestToCreateProductAPIKeyRequestEntity(c)
	})
	assert.Nil(t, got)
}

func TestFromCreateProductAPIKeyResponseEntityToHTTPResponse(t *testing.T) {
	got := FromCreateProductAPIKeyResponseEntityToHTTPResponse(&entity.CreateProductAPIKeyResponse{
		Product: entity.Product{ID: 7, Name: "mesher"},
		APIKey: entity.ProductAPIKey{
			ID: 42, ProductID: 7, Prefix: "tpk_abcdefgh", KeyHash: "secret-hash",
			CreatedAt: time.Date(2026, 11, 21, 12, 0, 0, 0, time.FixedZone("x", 3600)),
		},
		Key: "tpk_abcdefghXYZ",
	})
	assert.JSONEq(t, `{"apiKey":{"id":"`+FromIDToBase62(42)+`","product":"mesher","prefix":"tpk_abcdefgh","createdAt":"2026-11-21T11:00:00Z"},"key":"tpk_abcdefghXYZ"}`, string(got))
}

func TestFromHTTPRequestToRevokeProductAPIKeyRequestEntity(t *testing.T) {
	cases := map[string]*entity.RevokeProductAPIKeyRequest{
		"/products/mesher/keys/" + FromIDToBase62(42): {ProductName: "mesher", KeyID: 42},
		"/products/mesher/keys/0":                     nil,
	}
	for target, want := range cases {
		var got *entity.RevokeProductAPIKeyRequest
		run(t, "/products/:product/keys/:id", httptest.NewRequest(http.MethodGet, target, nil), func(c fiber.Ctx) {
			got = FromHTTPRequestToRevokeProductAPIKeyRequestEntity(c)
		})
		assert.Equal(t, want, got, target)
	}

	var got *entity.RevokeProductAPIKeyRequest
	run(t, "/keys/:id", httptest.NewRequest(http.MethodGet, "/keys/"+FromIDToBase62(42), nil), func(c fiber.Ctx) {
		got = FromHTTPRequestToRevokeProductAPIKeyRequestEntity(c)
	})
	assert.Nil(t, got, "missing product")
}

func TestFromHTTPRequestToAuthenticateProductRequestEntity(t *testing.T) {
	cases := map[string]*entity.AuthenticateProductRequest{
		"Bearer tpk_abc":   {Key: "tpk_abc"},
		"bearer  tpk_abc ": {Key: "tpk_abc"},
		"Bearer ":          nil,
		"Bearer":           nil,
		"Bearertpk_abc":    nil,
		"Basic dXNlcg==":   nil,
		"":                 nil,
	}
	for header, want := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if header != "" {
			req.Header.Set(fiber.HeaderAuthorization, header)
		}
		var got *entity.AuthenticateProductRequest
		run(t, "/", req, func(c fiber.Ctx) {
			got = FromHTTPRequestToAuthenticateProductRequestEntity(c)
		})
		assert.Equal(t, want, got, header)
	}
}
