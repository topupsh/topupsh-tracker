// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package topupsh

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type (
	// PlanLimit is one limit of a plan: at most Credits per window.
	PlanLimit struct {
		// Scope is "org" for a limit on the whole org, "user" for one on
		// each user.
		Scope string `json:"scope"`
		// Window is "fixed" for one on UTC calendar boundaries, "session"
		// for one that starts at the first charge after the last reset.
		Window string `json:"window"`
		// Unit is "hour", "day", "week" or "month"; the window lasts Count
		// of them, 1 to 1000.
		Unit    string `json:"unit"`
		Count   int32  `json:"count"`
		Credits int64  `json:"credits"`
	}

	// Plan is a named set of limits of the product, e.g. pro or max.
	Plan struct {
		Name string `json:"name"`
		// Limits are the plan's limits, org limits first; an empty list
		// is no limit.
		Limits    []PlanLimit `json:"limits"`
		CreatedAt time.Time   `json:"createdAt"`
		UpdatedAt time.Time   `json:"updatedAt"`
	}

	// GrantRequest gives a user extra credits, which expire one month
	// later, at the next 00:00 UTC.
	GrantRequest struct {
		// RequestID makes the grant safe to send again: topup.sh refuses a
		// reused request id with a 409 APIError, so a 409 on a retried
		// grant means it went through. Grant generates one when it is
		// empty.
		RequestID string `json:"requestId"`
		Org       string `json:"org"`
		User      string `json:"user"`
		Credits   int64  `json:"credits"`
	}

	// GrantResult is a grant just made.
	GrantResult struct {
		Grant
		RequestID string `json:"requestId"`
		Org       string `json:"org"`
		User      string `json:"user"`
		// BalanceAfter is the user's unexpired grant credits with this one.
		BalanceAfter int64 `json:"balanceAfter"`
	}
)

// Plans lists the product's plans, ordered by name.
func (c *Client) Plans(ctx context.Context) ([]Plan, error) {
	p, err := c.productPath()
	if err != nil {
		return nil, err
	}
	var rs struct {
		Plans []Plan `json:"plans"`
	}
	if _, err := c.do(ctx, http.MethodGet, p+"/plans", nil, nil, &rs); err != nil {
		return nil, err
	}
	return rs.Plans, nil
}

// SavePlan creates the product's plan named name, or replaces its limits.
// Names are 1 to 64 letters, digits, '.', '_' and '-'.
func (c *Client) SavePlan(ctx context.Context, name string, limits []PlanLimit) (*Plan, error) {
	p, err := c.productPath()
	if err != nil {
		return nil, err
	}
	if limits == nil {
		limits = []PlanLimit{}
	}
	body := struct {
		Limits []PlanLimit `json:"limits"`
	}{limits}
	var rs Plan
	if _, err := c.do(ctx, http.MethodPut, p+"/plans/"+url.PathEscape(name), nil, body, &rs); err != nil {
		return nil, err
	}
	return &rs, nil
}

// DeletePlan deletes the product's plan named name. A plan that is the
// default, or that an org or user is on, can't be deleted (409 APIError).
func (c *Client) DeletePlan(ctx context.Context, name string) error {
	p, err := c.productPath()
	if err != nil {
		return err
	}
	_, err = c.do(ctx, http.MethodDelete, p+"/plans/"+url.PathEscape(name), nil, nil, nil)
	return err
}

// SetDefaultPlan puts the orgs that are on no plan of their own on the plan
// named plan; an empty plan sets none, and such orgs can spend only grants.
func (c *Client) SetDefaultPlan(ctx context.Context, plan string) error {
	p, err := c.productPath()
	if err != nil {
		return err
	}
	body := struct {
		Plan *string `json:"plan"`
	}{optional(plan)}
	_, err = c.do(ctx, http.MethodPut, p+"/defaults", nil, body, &struct{}{})
	return err
}

// AssignPlan puts an org, or one user of it when user is not empty, on the
// plan named plan; an empty plan takes it off its own plan, back to the
// org's plan or the default.
func (c *Client) AssignPlan(ctx context.Context, org, user, plan string) error {
	if _, err := c.productPath(); err != nil {
		return err
	}
	path := "/api/v1/orgs/" + url.PathEscape(org)
	if user != "" {
		path += "/users/" + url.PathEscape(user)
	}
	body := struct {
		Product string  `json:"product"`
		Plan    *string `json:"plan"`
	}{c.product, optional(plan)}
	_, err := c.do(ctx, http.MethodPut, path+"/plan", nil, body, &struct{}{})
	return err
}

// Grant gives a user extra credits of the product. The ledger names the
// product as the grant's actor.
func (c *Client) Grant(ctx context.Context, rq GrantRequest) (*GrantResult, error) {
	if _, err := c.productPath(); err != nil {
		return nil, err
	}
	if rq.RequestID == "" {
		rq.RequestID = NewRequestID()
	}
	body := struct {
		Product string `json:"product"`
		GrantRequest
	}{c.product, rq}
	var rs GrantResult
	if _, err := c.do(ctx, http.MethodPost, "/api/v1/grants", nil, body, &rs); err != nil {
		return nil, err
	}
	return &rs, nil
}

// productPath is the escaped API path of the client's product; the plan
// and grant calls need Config.Product.
func (c *Client) productPath() (string, error) {
	if c.product == "" {
		return "", fmt.Errorf("%w: missing product", ErrInvalidConfig)
	}
	return "/api/v1/products/" + url.PathEscape(c.product), nil
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
