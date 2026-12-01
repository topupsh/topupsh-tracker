// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	creditadminctrl "github.com/topupsh/topupsh-tracker/backend/internal/controller/creditadmin"
	mapper "github.com/topupsh/topupsh-tracker/backend/internal/mapper/api"
)

// CreditAdmin handles the credit settings routes: root-only, except plans,
// default plans, plan assignments and grants, which a product's key may
// manage for its own product.
type CreditAdmin struct {
	controller creditadminctrl.Controller
}

// UpdateProductEnabled switches credit limiting on or off for a product.
func (h *CreditAdmin) UpdateProductEnabled(c fiber.Ctx) error {
	rq := mapper.FromHTTPRequestToSetProductEnabledRequestEntity(c)
	if rq == nil {
		return fiber.ErrBadRequest
	}
	rs, err := h.controller.SetProductEnabled(c.Context(), rq)
	if err != nil {
		return h.sendError(c, err, "failed to update product")
	}
	return sendJSON(c, fiber.StatusOK, mapper.FromSetProductEnabledResponseEntityToHTTPResponse(rs))
}

// ListPlans lists a product's plans.
func (h *CreditAdmin) ListPlans(c fiber.Ctx) error {
	rq := mapper.FromHTTPRequestToListPlansRequestEntity(c)
	if rq == nil {
		return fiber.ErrBadRequest
	}
	rs, err := h.controller.ListPlans(c.Context(), rq)
	if err != nil {
		return h.sendError(c, err, "failed to list plans")
	}
	return sendJSON(c, fiber.StatusOK, mapper.FromListPlansResponseEntityToHTTPResponse(rs))
}

// UpdatePlan creates a product's plan, or replaces its limits.
func (h *CreditAdmin) UpdatePlan(c fiber.Ctx) error {
	rq := mapper.FromHTTPRequestToSavePlanRequestEntity(c)
	if rq == nil {
		return fiber.ErrBadRequest
	}
	rs, err := h.controller.SavePlan(c.Context(), rq)
	if err != nil {
		return h.sendError(c, err, "failed to save plan")
	}
	return sendJSON(c, fiber.StatusOK, mapper.FromSavePlanResponseEntityToHTTPResponse(rs))
}

// DeletePlan deletes a product's plan nobody is on.
func (h *CreditAdmin) DeletePlan(c fiber.Ctx) error {
	rq := mapper.FromHTTPRequestToDeletePlanRequestEntity(c)
	if rq == nil {
		return fiber.ErrBadRequest
	}
	if _, err := h.controller.DeletePlan(c.Context(), rq); err != nil {
		return h.sendError(c, err, "failed to delete plan")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// UpdatePlanAssignment puts an org, or one user of it, on a plan.
func (h *CreditAdmin) UpdatePlanAssignment(c fiber.Ctx) error {
	rq := mapper.FromHTTPRequestToAssignPlanRequestEntity(c)
	if rq == nil {
		return fiber.ErrBadRequest
	}
	rs, err := h.controller.AssignPlan(c.Context(), rq)
	if err != nil {
		return h.sendError(c, err, "failed to assign plan")
	}
	return sendJSON(c, fiber.StatusOK, mapper.FromAssignPlanResponseEntityToHTTPResponse(rs))
}

// CreateGrant gives a user extra credits.
func (h *CreditAdmin) CreateGrant(c fiber.Ctx) error {
	rq := mapper.FromHTTPRequestToCreateGrantRequestEntity(c)
	if rq == nil {
		return fiber.ErrBadRequest
	}
	rs, err := h.controller.CreateGrant(c.Context(), rq)
	if err != nil {
		return h.sendError(c, err, "failed to create grant")
	}
	return sendJSON(c, fiber.StatusCreated, mapper.FromCreateGrantResponseEntityToHTTPResponse(rs))
}

// UpdateProductDefaults sets the plan of the orgs on none of their own.
func (h *CreditAdmin) UpdateProductDefaults(c fiber.Ctx) error {
	rq := mapper.FromHTTPRequestToSetProductDefaultsRequestEntity(c)
	if rq == nil {
		return fiber.ErrBadRequest
	}
	rs, err := h.controller.SetProductDefaults(c.Context(), rq)
	if err != nil {
		return h.sendError(c, err, "failed to update defaults")
	}
	return sendJSON(c, fiber.StatusOK, mapper.FromSetProductDefaultsResponseEntityToHTTPResponse(rs))
}

// ListProducts lists every product with its API keys and plans.
func (h *CreditAdmin) ListProducts(c fiber.Ctx) error {
	rs, err := h.controller.ListProducts(c.Context(), mapper.FromHTTPRequestToListProductsRequestEntity(c))
	if err != nil {
		return h.sendError(c, err, "failed to list products")
	}
	return sendJSON(c, fiber.StatusOK, mapper.FromListProductsResponseEntityToHTTPResponse(rs))
}

// ListOrgUsage lists a product's orgs, their plans and windows.
func (h *CreditAdmin) ListOrgUsage(c fiber.Ctx) error {
	rq := mapper.FromHTTPRequestToListOrgUsageRequestEntity(c)
	if rq == nil {
		return fiber.ErrBadRequest
	}
	rs, err := h.controller.ListOrgUsage(c.Context(), rq)
	if err != nil {
		return h.sendError(c, err, "failed to list orgs")
	}
	return sendJSON(c, fiber.StatusOK, mapper.FromListOrgUsageResponseEntityToHTTPResponse(rs))
}

// ListUserUsage lists a product's users, their plans, windows and grants.
func (h *CreditAdmin) ListUserUsage(c fiber.Ctx) error {
	rq := mapper.FromHTTPRequestToListUserUsageRequestEntity(c)
	if rq == nil {
		return fiber.ErrBadRequest
	}
	rs, err := h.controller.ListUserUsage(c.Context(), rq)
	if err != nil {
		return h.sendError(c, err, "failed to list users")
	}
	return sendJSON(c, fiber.StatusOK, mapper.FromListUserUsageResponseEntityToHTTPResponse(rs))
}

// sendError maps a controller error to its status; anything unexpected is
// logged and answered with msg.
func (h *CreditAdmin) sendError(c fiber.Ctx, err error, msg string) error {
	switch {
	case errors.Is(err, creditadminctrl.ErrProductNotFound),
		errors.Is(err, creditadminctrl.ErrPlanNotFound):
		return sendError(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, creditadminctrl.ErrInvalidOrg),
		errors.Is(err, creditadminctrl.ErrInvalidUser),
		errors.Is(err, creditadminctrl.ErrInvalidLimit),
		errors.Is(err, creditadminctrl.ErrDuplicateLimit),
		errors.Is(err, creditadminctrl.ErrInvalidPlan),
		errors.Is(err, creditadminctrl.ErrInvalidCredits),
		errors.Is(err, creditadminctrl.ErrInvalidRequestID):
		return sendError(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, creditadminctrl.ErrForbidden):
		return sendError(c, fiber.StatusForbidden, err.Error())
	case errors.Is(err, creditadminctrl.ErrRequestConflict),
		errors.Is(err, creditadminctrl.ErrPlanInUse):
		return sendError(c, fiber.StatusConflict, err.Error())
	}
	logServerError(c, err)
	return sendError(c, fiber.StatusInternalServerError, msg)
}
