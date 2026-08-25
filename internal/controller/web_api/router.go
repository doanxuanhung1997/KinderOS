package web_api

import "github.com/gin-gonic/gin"

// Deps are the controllers and middleware the Website Admin group needs.
// Middleware handlers are built in the composition root so the group stays
// unaware of how auth/tenant are constructed.
type Deps struct {
	Auth   gin.HandlerFunc // verifies the bearer token
	Tenant gin.HandlerFunc // resolves (school_id, acting_role) constrained to owner/admin

	School *SchoolController
}

// RegisterRoutes mounts /web-api/v1 with the Auth + Tenant middleware applied to
// every business route.
func RegisterRoutes(r *gin.Engine, d Deps) {
	api := r.Group("/web-api/v1")
	api.Use(d.Auth, d.Tenant)

	api.GET("/school", d.School.Get)
	api.PATCH("/school", d.School.Update)

	// Additional resources (students, classes, leads, tuition, ...) are mounted
	// here as their controllers are implemented, each reusing the shared domain
	// services.
}
