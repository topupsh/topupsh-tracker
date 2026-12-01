// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	authctrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/auth"
	balancectrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/balance"
	productkeyctrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/productkey"
	setupctrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/setup"
	mapper "github.com/topupsh/topupsh-tracker/backend/internal/mapper/api"
)

// Authenticate rejects requests without a valid session cookie and stores
// the user ID for the handlers behind it.
func Authenticate(controller authctrl.Controller) fiber.Handler {
	return func(c fiber.Ctx) error {
		rq := mapper.FromHTTPRequestToAuthenticateRequestEntity(c)
		if rq == nil {
			return sendError(c, fiber.StatusUnauthorized, "unauthorized")
		}
		rs, err := controller.Authenticate(c.Context(), rq)
		if err != nil {
			return sendError(c, fiber.StatusUnauthorized, "unauthorized")
		}
		c.Locals(mapper.LocalUserID, rs.UserID)
		return c.Next()
	}
}

// AuthenticateProduct rejects requests without an active product API key
// in "Authorization: Bearer <key>" and stores the calling product's ID for
// the handlers behind it, so they only reach that product's credits.
func AuthenticateProduct(controller productkeyctrl.Controller) fiber.Handler {
	return func(c fiber.Ctx) error {
		rq := mapper.FromHTTPRequestToAuthenticateProductRequestEntity(c)
		if rq == nil {
			return sendError(c, fiber.StatusUnauthorized, "unauthorized")
		}
		rs, err := controller.AuthenticateProduct(c.Context(), rq)
		if errors.Is(err, productkeyctrl.ErrInvalidKey) {
			return sendError(c, fiber.StatusUnauthorized, "unauthorized")
		}
		if err != nil {
			logServerError(c, err)
			return sendError(c, fiber.StatusInternalServerError, "failed to authenticate")
		}
		c.Locals(mapper.LocalProductID, rs.Product.ID)
		return c.Next()
	}
}

// AuthenticateReader lets three kinds of readers through and stores which
// one called: a product with its API key in "Authorization: Bearer tpk_..."
// (as AuthenticateProduct), a user with a view token their product issued
// in "Authorization: Bearer <token>", or, without an Authorization header,
// the root admin with the root session cookie.
func AuthenticateReader(keys productkeyctrl.Controller, setup setupctrl.Controller, balances balancectrl.Controller) fiber.Handler {
	product, root := AuthenticateProduct(keys), AuthenticateRoot(setup)
	return func(c fiber.Ctx) error {
		rq := mapper.FromHTTPRequestToAuthenticateViewerRequestEntity(c)
		switch {
		case rq == nil:
			c.Locals(mapper.LocalRoot, true)
			return root(c)
		case strings.HasPrefix(rq.Token, productkeyctrl.KeyPrefix):
			return product(c)
		}
		rs, err := balances.AuthenticateViewer(c.Context(), rq)
		if err != nil {
			return sendError(c, fiber.StatusUnauthorized, "unauthorized")
		}
		c.Locals(mapper.LocalViewer, rs.Viewer)
		return c.Next()
	}
}

// AuthenticateManager lets through who may manage a product's plans and
// grants: a product with its API key in "Authorization: Bearer tpk_..." (as
// AuthenticateProduct; the controller keeps it to its own product), or,
// without an Authorization header, the root admin with the root session
// cookie. A view token is not enough.
func AuthenticateManager(keys productkeyctrl.Controller, setup setupctrl.Controller) fiber.Handler {
	product, root := AuthenticateProduct(keys), AuthenticateRoot(setup)
	return func(c fiber.Ctx) error {
		rq := mapper.FromHTTPRequestToAuthenticateViewerRequestEntity(c)
		switch {
		case rq == nil:
			return root(c)
		case strings.HasPrefix(rq.Token, productkeyctrl.KeyPrefix):
			return product(c)
		}
		return sendError(c, fiber.StatusUnauthorized, "unauthorized")
	}
}
