// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/topupsh/topupsh-tracker/backend/internal/data/entity"
	"github.com/topupsh/topupsh-tracker/backend/internal/data/view"
)

// FromHTTPRequestToSetServiceEnabledRequestEntity reads PUT
// /api/v1/services/:service/enabled; enabled is required.
func FromHTTPRequestToSetServiceEnabledRequestEntity(c fiber.Ctx) *entity.SetServiceEnabledRequest {
	var rq view.SetServiceEnabledRequest
	name := c.Params("service")
	if err := json.Unmarshal(c.Body(), &rq); err != nil || name == "" || rq.Enabled == nil {
		return nil
	}
	return &entity.SetServiceEnabledRequest{ServiceName: name, Enabled: *rq.Enabled}
}

// FromSetServiceEnabledResponseEntityToHTTPResponse renders the service.
func FromSetServiceEnabledResponseEntityToHTTPResponse(rs *entity.SetServiceEnabledResponse) []byte {
	return marshal(FromServiceEntityToServiceView(rs.Service))
}

// FromServiceEntityToServiceView maps a service to its JSON form.
func FromServiceEntityToServiceView(e entity.Service) view.Service {
	return view.Service{Name: e.Name, Enabled: e.Enabled}
}

// FromHTTPRequestToSetServiceDefaultsRequestEntity reads PUT
// /services/{service}/defaults; a missing or null plan is none.
func FromHTTPRequestToSetServiceDefaultsRequestEntity(c fiber.Ctx) *entity.SetServiceDefaultsRequest {
	var rq view.SetServiceDefaultsRequest
	name := c.Params("service")
	if err := json.Unmarshal(c.Body(), &rq); err != nil || name == "" {
		return nil
	}
	return &entity.SetServiceDefaultsRequest{ServiceName: name, Plan: fromOptional(rq.Plan)}
}

func FromSetServiceDefaultsResponseEntityToHTTPResponse(rs *entity.SetServiceDefaultsResponse) []byte {
	return marshal(view.ServiceDefaults{Service: rs.Service.Name, DefaultPlan: optional(rs.Plan)})
}

// FromHTTPRequestToListPlansRequestEntity reads GET
// /api/v1/services/:service/plans.
func FromHTTPRequestToListPlansRequestEntity(c fiber.Ctx) *entity.ListPlansRequest {
	name := c.Params("service")
	if name == "" {
		return nil
	}
	return &entity.ListPlansRequest{ServiceName: name}
}

// FromListPlansResponseEntityToHTTPResponse renders a service's plans.
func FromListPlansResponseEntityToHTTPResponse(rs *entity.ListPlansResponse) []byte {
	return marshal(view.ListPlansResponse{Service: rs.Service.Name, Plans: FromPlanEntitiesToPlanViews(rs.Plans)})
}

// FromHTTPRequestToSavePlanRequestEntity reads PUT
// /api/v1/services/:service/plans/:plan; limits are required, an empty
// list is no limit.
func FromHTTPRequestToSavePlanRequestEntity(c fiber.Ctx) *entity.SavePlanRequest {
	var rq view.SavePlanRequest
	name, plan := c.Params("service"), c.Params("plan")
	if err := json.Unmarshal(c.Body(), &rq); err != nil || name == "" || plan == "" || rq.Limits == nil {
		return nil
	}
	limits := make([]entity.PlanLimit, len(*rq.Limits))
	for i, l := range *rq.Limits {
		limits[i] = entity.PlanLimit{
			Scope: entity.LimitScope(l.Scope), Window: entity.WindowType(l.Window), Unit: entity.PeriodUnit(l.Unit), Count: l.Count, Credits: l.Credits,
		}
	}
	return &entity.SavePlanRequest{ServiceName: name, Name: plan, Limits: limits}
}

// FromSavePlanResponseEntityToHTTPResponse renders the saved plan.
func FromSavePlanResponseEntityToHTTPResponse(rs *entity.SavePlanResponse) []byte {
	return marshal(view.ServicePlan{Service: rs.Service.Name, Plan: FromPlanEntityToPlanView(rs.Plan)})
}

// FromHTTPRequestToDeletePlanRequestEntity reads DELETE
// /api/v1/services/:service/plans/:plan.
func FromHTTPRequestToDeletePlanRequestEntity(c fiber.Ctx) *entity.DeletePlanRequest {
	name, plan := c.Params("service"), c.Params("plan")
	if name == "" || plan == "" {
		return nil
	}
	return &entity.DeletePlanRequest{ServiceName: name, Name: plan}
}

// FromHTTPRequestToAssignPlanRequestEntity reads PUT
// /api/v1/orgs/:org/plan and PUT /api/v1/orgs/:org/users/:user/plan;
// service is required, a missing or null plan takes the org or user off
// its own.
func FromHTTPRequestToAssignPlanRequestEntity(c fiber.Ctx) *entity.AssignPlanRequest {
	var rq view.AssignPlanRequest
	org := c.Params("org")
	if err := json.Unmarshal(c.Body(), &rq); err != nil || org == "" || rq.Service == "" {
		return nil
	}
	return &entity.AssignPlanRequest{ServiceName: rq.Service, OrgID: org, UserID: c.Params("user"), Plan: fromOptional(rq.Plan)}
}

// FromAssignPlanResponseEntityToHTTPResponse renders the assignment.
func FromAssignPlanResponseEntityToHTTPResponse(rs *entity.AssignPlanResponse) []byte {
	return marshal(view.PlanAssignment{Service: rs.Service.Name, Org: rs.OrgID, User: rs.UserID, Plan: optional(rs.Plan)})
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

func FromHTTPRequestToListServicesRequestEntity(fiber.Ctx) *entity.ListServicesRequest {
	return &entity.ListServicesRequest{}
}

func FromListServicesResponseEntityToHTTPResponse(rs *entity.ListServicesResponse) []byte {
	services := make([]view.ServiceDetail, 0, len(rs.Services))
	for _, s := range rs.Services {
		keys := make([]view.ServiceAPIKey, 0, len(s.APIKeys))
		for _, k := range s.APIKeys {
			keys = append(keys, FromServiceAPIKeyEntityToServiceAPIKeyView(s.Service.Name, k))
		}
		d := view.ServiceDetail{
			Service:   FromServiceEntityToServiceView(s.Service),
			CreatedAt: s.Service.CreatedAt.UTC().Format(time.RFC3339),
			APIKeys:   keys,
			Plans:     FromPlanEntitiesToPlanViews(s.Plans),
		}
		for _, p := range s.Plans {
			if s.Service.DefaultPlanID != nil && *s.Service.DefaultPlanID == p.ID {
				d.DefaultPlan = &p.Name
			}
		}
		services = append(services, d)
	}
	return marshal(view.ListServicesResponse{Services: services})
}

func FromHTTPRequestToListOrgUsageRequestEntity(c fiber.Ctx) *entity.ListOrgUsageRequest {
	name := c.Params("service")
	if name == "" {
		return nil
	}
	return &entity.ListOrgUsageRequest{ServiceName: name}
}

func FromListOrgUsageResponseEntityToHTTPResponse(rs *entity.ListOrgUsageResponse) []byte {
	orgs := make([]view.AdminOrgUsage, 0, len(rs.Orgs))
	for _, o := range rs.Orgs {
		orgs = append(orgs, view.AdminOrgUsage{
			Org: o.OrgID, Plan: optional(o.Plan), Custom: o.Custom, Windows: FromWindowUsageEntitiesToWindowUsageViews(o.Windows),
		})
	}
	return marshal(view.ListOrgUsageResponse{Service: rs.Service.Name, Orgs: orgs})
}

func FromHTTPRequestToListUserUsageRequestEntity(c fiber.Ctx) *entity.ListUserUsageRequest {
	name := c.Params("service")
	if name == "" {
		return nil
	}
	return &entity.ListUserUsageRequest{ServiceName: name, OrgID: c.Query("org")}
}

func FromListUserUsageResponseEntityToHTTPResponse(rs *entity.ListUserUsageResponse) []byte {
	users := make([]view.UserUsage, 0, len(rs.Users))
	for _, u := range rs.Users {
		users = append(users, view.UserUsage{
			Org: u.OrgID, User: u.UserID, Plan: optional(u.Plan), Custom: u.Custom,
			Windows: FromWindowUsageEntitiesToWindowUsageViews(u.Windows), Grants: u.Grants,
		})
	}
	return marshal(view.ListUserUsageResponse{Service: rs.Service.Name, Users: users, Truncated: rs.Truncated})
}

// FromHTTPRequestToCreateGrantRequestEntity reads POST /api/v1/grants;
// service is required, the controller checks the rest.
func FromHTTPRequestToCreateGrantRequestEntity(c fiber.Ctx) *entity.CreateGrantRequest {
	var rq view.CreateGrantRequest
	if err := json.Unmarshal(c.Body(), &rq); err != nil || rq.Service == "" {
		return nil
	}
	return &entity.CreateGrantRequest{RequestID: rq.RequestID, ServiceName: rq.Service, OrgID: rq.Org, UserID: rq.User, Credits: rq.Credits}
}

// FromCreateGrantResponseEntityToHTTPResponse renders the new grant.
func FromCreateGrantResponseEntityToHTTPResponse(rs *entity.CreateGrantResponse) []byte {
	return marshal(view.Grant{
		ID:           FromIDToBase62(rs.Bucket.ID),
		RequestID:    rs.LedgerEntry.RequestID,
		Service:      rs.Service.Name,
		Org:          rs.Bucket.OrgID,
		User:         rs.Bucket.UserID,
		Credits:      rs.Bucket.Amount,
		Remaining:    rs.Bucket.Remaining,
		CreatedAt:    rs.Bucket.CreatedAt.UTC().Format(time.RFC3339),
		ExpiresAt:    rs.Bucket.ExpiresAt.UTC().Format(time.RFC3339),
		BalanceAfter: rs.LedgerEntry.BalanceAfter,
	})
}
