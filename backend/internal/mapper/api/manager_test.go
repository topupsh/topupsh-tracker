// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
)

// TestManagerRequests_CallerProductID checks that the requests a product's
// key may make carry the calling product, and none for the root admin.
func TestManagerRequests_CallerProductID(t *testing.T) {
	cases := []struct {
		route, target, body string
		read                func(c fiber.Ctx) int64
	}{
		{"/products/:product/plans", "/products/mesher/plans", ``, func(c fiber.Ctx) int64 {
			return FromHTTPRequestToListPlansRequestEntity(c).CallerProductID
		}},
		{"/products/:product/plans/:plan", "/products/mesher/plans/pro", `{"limits":[]}`, func(c fiber.Ctx) int64 {
			return FromHTTPRequestToSavePlanRequestEntity(c).CallerProductID
		}},
		{"/products/:product/plans/:plan", "/products/mesher/plans/pro", ``, func(c fiber.Ctx) int64 {
			return FromHTTPRequestToDeletePlanRequestEntity(c).CallerProductID
		}},
		{"/products/:product/defaults", "/products/mesher/defaults", `{"plan":"pro"}`, func(c fiber.Ctx) int64 {
			return FromHTTPRequestToSetProductDefaultsRequestEntity(c).CallerProductID
		}},
		{"/orgs/:org/plan", "/orgs/o1/plan", `{"product":"mesher"}`, func(c fiber.Ctx) int64 {
			return FromHTTPRequestToAssignPlanRequestEntity(c).CallerProductID
		}},
		{"/grants", "/grants", `{"product":"mesher"}`, func(c fiber.Ctx) int64 {
			return FromHTTPRequestToCreateGrantRequestEntity(c).CallerProductID
		}},
	}
	for _, tc := range cases {
		var asKey, asRoot int64
		run(t, tc.route, httptest.NewRequest(http.MethodGet, tc.target, bytes.NewBufferString(tc.body)), func(c fiber.Ctx) {
			asRoot = tc.read(c)
			c.Locals(LocalProductID, int64(7))
			asKey = tc.read(c)
		})
		assert.Equal(t, int64(7), asKey, tc.target)
		assert.Zero(t, asRoot, tc.target)
	}
}
