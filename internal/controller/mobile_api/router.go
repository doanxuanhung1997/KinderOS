// Package mobile_api holds HTTP controllers for the single mobile app
// (Teacher Mode + Parent Mode, ADR-002). The client sends X-Acting-Role to
// select the mode; the Tenant middleware verifies membership (ADR-011).
package mobile_api

import "github.com/gin-gonic/gin"

// Deps are the controllers and middleware the mobile group needs.
type Deps struct {
	Auth   gin.HandlerFunc // verifies the bearer token
	Tenant gin.HandlerFunc // resolves (school_id, acting_role) constrained to teacher/parent
}

// RegisterRoutes mounts /mobile-api/v1. Business routes (today, attendance,
// daily-reports, timeline, tuition, leave-requests) are added here as their
// controllers land, reusing the same shared domain services as web_api.
func RegisterRoutes(r *gin.Engine, d Deps) {
	api := r.Group("/mobile-api/v1")
	api.Use(d.Auth, d.Tenant)

	_ = api // routes added incrementally per roadmap Milestone 4+
}
