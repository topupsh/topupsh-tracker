// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"encoding/json"
	"net/url"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/view"
)

// FromHTTPRequestToSetProductEnabledRequestEntity reads PUT
// /api/v1/products/:product/enabled; enabled is required.
func FromHTTPRequestToSetProductEnabledRequestEntity(c fiber.Ctx) *entity.SetProductEnabledRequest {
	var rq view.SetProductEnabledRequest
	name := c.Params("product")
	if err := json.Unmarshal(c.Body(), &rq); err != nil || name == "" || rq.Enabled == nil {
		return nil
	}
	return &entity.SetProductEnabledRequest{ProductName: name, Enabled: *rq.Enabled}
}

// FromSetProductEnabledResponseEntityToHTTPResponse renders the product.
func FromSetProductEnabledResponseEntityToHTTPResponse(rs *entity.SetProductEnabledResponse) []byte {
	return marshal(FromProductEntityToProductView(rs.Product))
}

// FromProductEntityToProductView maps a product to its JSON form.
func FromProductEntityToProductView(e entity.Product) view.Product {
	return view.Product{Name: e.Name, Enabled: e.Enabled}
}

// FromHTTPRequestToSetProductDefaultsRequestEntity reads PUT
// /products/{product}/defaults; a missing or null plan is none.
func FromHTTPRequestToSetProductDefaultsRequestEntity(c fiber.Ctx) *entity.SetProductDefaultsRequest {
	var rq view.SetProductDefaultsRequest
	name := c.Params("product")
	if err := json.Unmarshal(c.Body(), &rq); err != nil || name == "" {
		return nil
	}
	return &entity.SetProductDefaultsRequest{ProductName: name, CallerProductID: callerProductID(c), Plan: fromOptional(rq.Plan)}
}

func FromSetProductDefaultsResponseEntityToHTTPResponse(rs *entity.SetProductDefaultsResponse) []byte {
	return marshal(view.ProductDefaults{Product: rs.Product.Name, DefaultPlan: optional(rs.Plan)})
}

// FromHTTPRequestToListPlansRequestEntity reads GET
// /api/v1/products/:product/plans.
func FromHTTPRequestToListPlansRequestEntity(c fiber.Ctx) *entity.ListPlansRequest {
	name := c.Params("product")
	if name == "" {
		return nil
	}
	return &entity.ListPlansRequest{ProductName: name, CallerProductID: callerProductID(c)}
}

// FromListPlansResponseEntityToHTTPResponse renders a product's plans.
func FromListPlansResponseEntityToHTTPResponse(rs *entity.ListPlansResponse) []byte {
	return marshal(view.ListPlansResponse{Product: rs.Product.Name, Plans: FromPlanEntitiesToPlanViews(rs.Plans)})
}

// FromHTTPRequestToSavePlanRequestEntity reads PUT
// /api/v1/products/:product/plans/:plan; limits are required, an empty
// list is no limit.
func FromHTTPRequestToSavePlanRequestEntity(c fiber.Ctx) *entity.SavePlanRequest {
	var rq view.SavePlanRequest
	name, plan := c.Params("product"), c.Params("plan")
	if err := json.Unmarshal(c.Body(), &rq); err != nil || name == "" || plan == "" || rq.Limits == nil {
		return nil
	}
	limits := make([]entity.PlanLimit, len(*rq.Limits))
	for i, l := range *rq.Limits {
		limits[i] = entity.PlanLimit{
			Scope: entity.LimitScope(l.Scope), Window: entity.WindowType(l.Window), Unit: entity.PeriodUnit(l.Unit), Count: l.Count, Credits: l.Credits,
		}
	}
	return &entity.SavePlanRequest{ProductName: name, CallerProductID: callerProductID(c), Name: plan, Limits: limits}
}

// FromSavePlanResponseEntityToHTTPResponse renders the saved plan.
func FromSavePlanResponseEntityToHTTPResponse(rs *entity.SavePlanResponse) []byte {
	return marshal(view.ProductPlan{Product: rs.Product.Name, Plan: FromPlanEntityToPlanView(rs.Plan)})
}

// FromHTTPRequestToDeletePlanRequestEntity reads DELETE
// /api/v1/products/:product/plans/:plan.
func FromHTTPRequestToDeletePlanRequestEntity(c fiber.Ctx) *entity.DeletePlanRequest {
	name, plan := c.Params("product"), c.Params("plan")
	if name == "" || plan == "" {
		return nil
	}
	return &entity.DeletePlanRequest{ProductName: name, CallerProductID: callerProductID(c), Name: plan}
}

// FromHTTPRequestToAssignPlanRequestEntity reads PUT
// /api/v1/orgs/:org/plan and PUT /api/v1/orgs/:org/users/:user/plan;
// product is required, a missing or null plan takes the org or user off
// its own. The org and user IDs are path-escaped, so an ID may hold any
// character, '/' included.
func FromHTTPRequestToAssignPlanRequestEntity(c fiber.Ctx) *entity.AssignPlanRequest {
	var rq view.AssignPlanRequest
	org, errOrg := url.PathUnescape(c.Params("org"))
	user, errUser := url.PathUnescape(c.Params("user"))
	if err := json.Unmarshal(c.Body(), &rq); err != nil || errOrg != nil || errUser != nil || org == "" || rq.Product == "" {
		return nil
	}
	return &entity.AssignPlanRequest{ProductName: rq.Product, CallerProductID: callerProductID(c), OrgID: org, UserID: user, Plan: fromOptional(rq.Plan)}
}

// FromAssignPlanResponseEntityToHTTPResponse renders the assignment.
func FromAssignPlanResponseEntityToHTTPResponse(rs *entity.AssignPlanResponse) []byte {
	return marshal(view.PlanAssignment{Product: rs.Product.Name, Org: rs.OrgID, User: rs.UserID, Plan: optional(rs.Plan)})
}

// FromPlanEntityToPlanView maps a plan to its JSON form.
func FromPlanEntityToPlanView(e entity.Plan) view.Plan {
	v := view.Plan{
		Name: e.Name, Limits: make([]view.PlanLimit, len(e.Limits)),
		CreatedAt: e.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: e.UpdatedAt.UTC().Format(time.RFC3339),
	}
	for i, l := range e.Limits {
		v.Limits[i] = fromPlanLimitEntity(l)
	}
	return v
}

// FromPlanEntitiesToPlanViews maps plans to their JSON form.
func FromPlanEntitiesToPlanViews(es []entity.Plan) []view.Plan {
	vs := make([]view.Plan, len(es))
	for i, e := range es {
		vs[i] = FromPlanEntityToPlanView(e)
	}
	return vs
}

// FromWindowUsageEntitiesToWindowUsageViews maps window usages to their
// JSON form.
func FromWindowUsageEntitiesToWindowUsageViews(es []entity.WindowUsage) []view.WindowUsage {
	vs := make([]view.WindowUsage, len(es))
	for i, e := range es {
		vs[i] = view.WindowUsage{
			PlanLimit: fromPlanLimitEntity(e.Limit), Used: e.Used, Remaining: e.Remaining,
			StartedAt: optionalTime(e.StartedAt), ResetsAt: optionalTime(e.ResetsAt),
		}
	}
	return vs
}

func fromPlanLimitEntity(l entity.PlanLimit) view.PlanLimit {
	return view.PlanLimit{Scope: string(l.Scope), Window: string(l.Window), Unit: string(l.Unit), Count: l.Count, Credits: l.Credits}
}

// optional is s, or nil when it is empty.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// fromOptional is *s, or "" for nil.
func fromOptional(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// optionalTime is t in RFC 3339, or nil for nil.
func optionalTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

func FromHTTPRequestToListProductsRequestEntity(fiber.Ctx) *entity.ListProductsRequest {
	return &entity.ListProductsRequest{}
}

func FromListProductsResponseEntityToHTTPResponse(rs *entity.ListProductsResponse) []byte {
	products := make([]view.ProductDetail, 0, len(rs.Products))
	for _, s := range rs.Products {
		keys := make([]view.ProductAPIKey, 0, len(s.APIKeys))
		for _, k := range s.APIKeys {
			keys = append(keys, FromProductAPIKeyEntityToProductAPIKeyView(s.Product.Name, k))
		}
		d := view.ProductDetail{
			Product:   FromProductEntityToProductView(s.Product),
			CreatedAt: s.Product.CreatedAt.UTC().Format(time.RFC3339),
			APIKeys:   keys,
			Plans:     FromPlanEntitiesToPlanViews(s.Plans),
		}
		for _, p := range s.Plans {
			if s.Product.DefaultPlanID != nil && *s.Product.DefaultPlanID == p.ID {
				d.DefaultPlan = &p.Name
			}
		}
		products = append(products, d)
	}
	return marshal(view.ListProductsResponse{Products: products})
}

func FromHTTPRequestToListOrgUsageRequestEntity(c fiber.Ctx) *entity.ListOrgUsageRequest {
	name := c.Params("product")
	if name == "" {
		return nil
	}
	return &entity.ListOrgUsageRequest{ProductName: name}
}

func FromListOrgUsageResponseEntityToHTTPResponse(rs *entity.ListOrgUsageResponse) []byte {
	orgs := make([]view.AdminOrgUsage, 0, len(rs.Orgs))
	for _, o := range rs.Orgs {
		orgs = append(orgs, view.AdminOrgUsage{
			Org: o.OrgID, Plan: optional(o.Plan), Custom: o.Custom, Windows: FromWindowUsageEntitiesToWindowUsageViews(o.Windows),
		})
	}
	return marshal(view.ListOrgUsageResponse{Product: rs.Product.Name, Orgs: orgs})
}

func FromHTTPRequestToListUserUsageRequestEntity(c fiber.Ctx) *entity.ListUserUsageRequest {
	name := c.Params("product")
	if name == "" {
		return nil
	}
	return &entity.ListUserUsageRequest{ProductName: name, OrgID: c.Query("org")}
}

func FromListUserUsageResponseEntityToHTTPResponse(rs *entity.ListUserUsageResponse) []byte {
	users := make([]view.UserUsage, 0, len(rs.Users))
	for _, u := range rs.Users {
		users = append(users, view.UserUsage{
			Org: u.OrgID, User: u.UserID, Plan: optional(u.Plan), Custom: u.Custom,
			Windows: FromWindowUsageEntitiesToWindowUsageViews(u.Windows), Grants: u.Grants,
		})
	}
	return marshal(view.ListUserUsageResponse{Product: rs.Product.Name, Users: users, Truncated: rs.Truncated})
}

// FromHTTPRequestToCreateGrantRequestEntity reads POST /api/v1/grants;
// product is required, the controller checks the rest.
func FromHTTPRequestToCreateGrantRequestEntity(c fiber.Ctx) *entity.CreateGrantRequest {
	var rq view.CreateGrantRequest
	if err := json.Unmarshal(c.Body(), &rq); err != nil || rq.Product == "" {
		return nil
	}
	return &entity.CreateGrantRequest{RequestID: rq.RequestID, ProductName: rq.Product, CallerProductID: callerProductID(c), OrgID: rq.Org, UserID: rq.User, Credits: rq.Credits}
}

// FromCreateGrantResponseEntityToHTTPResponse renders the new grant.
func FromCreateGrantResponseEntityToHTTPResponse(rs *entity.CreateGrantResponse) []byte {
	return marshal(view.Grant{
		ID:           FromIDToBase62(rs.Bucket.ID),
		RequestID:    rs.LedgerEntry.RequestID,
		Product:      rs.Product.Name,
		Org:          rs.Bucket.OrgID,
		User:         rs.Bucket.UserID,
		Credits:      rs.Bucket.Amount,
		Remaining:    rs.Bucket.Remaining,
		CreatedAt:    rs.Bucket.CreatedAt.UTC().Format(time.RFC3339),
		ExpiresAt:    rs.Bucket.ExpiresAt.UTC().Format(time.RFC3339),
		BalanceAfter: rs.LedgerEntry.BalanceAfter,
	})
}

// callerProductID is the product whose API key made the call, as the
// manager auth middleware stores it; 0 for the root admin.
func callerProductID(c fiber.Ctx) int64 {
	id, _ := c.Locals(LocalProductID).(int64)
	return id
}
