// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	productkeyctrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/productkey"
	mapper "github.com/topupsh/topupsh-tracker/backend/internal/mapper/api"
)

// ProductKey handles the root-only product API key routes.
type ProductKey struct {
	controller productkeyctrl.Controller
}

// Create issues a new API key for a product and shows it, the only time
// it is shown.
func (h *ProductKey) Create(c fiber.Ctx) error {
	rq := mapper.FromHTTPRequestToCreateProductAPIKeyRequestEntity(c)
	if rq == nil {
		return fiber.ErrBadRequest
	}
	rs, err := h.controller.CreateProductAPIKey(c.Context(), rq)
	if errors.Is(err, productkeyctrl.ErrInvalidProductName) {
		return sendError(c, fiber.StatusBadRequest, err.Error())
	}
	if err != nil {
		logServerError(c, err)
		return sendError(c, fiber.StatusInternalServerError, "failed to create api key")
	}
	return sendJSON(c, fiber.StatusCreated, mapper.FromCreateProductAPIKeyResponseEntityToHTTPResponse(rs))
}

// Delete revokes one of a product's API keys.
func (h *ProductKey) Delete(c fiber.Ctx) error {
	rq := mapper.FromHTTPRequestToRevokeProductAPIKeyRequestEntity(c)
	if rq == nil {
		return fiber.ErrBadRequest
	}
	_, err := h.controller.RevokeProductAPIKey(c.Context(), rq)
	if errors.Is(err, productkeyctrl.ErrProductNotFound) || errors.Is(err, productkeyctrl.ErrKeyNotFound) {
		return sendError(c, fiber.StatusNotFound, err.Error())
	}
	if err != nil {
		logServerError(c, err)
		return sendError(c, fiber.StatusInternalServerError, "failed to revoke api key")
	}
	return c.SendStatus(fiber.StatusNoContent)
}
