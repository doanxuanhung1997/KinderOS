// Package identity_api holds the shared authentication endpoints
// (/identity-api/v1) used by both the Website Admin and Mobile clients
// (07-api.md §1). login/refresh/logout are PUBLIC (they issue tokens rather
// than require one); /me requires a valid access token but no tenant context.
package identity_api

import "github.com/gin-gonic/gin"

// Deps are the middleware and controller the auth group needs.
type Deps struct {
	Auth       gin.HandlerFunc // verifies the bearer token (for authed routes)
	Controller *AuthController
}

// RegisterRoutes mounts /identity-api/v1. login/refresh/logout are public; /me
// requires a valid access token (Auth middleware) but no tenant context.
func RegisterRoutes(r *gin.Engine, d Deps) {
	api := r.Group("/identity-api/v1")

	api.POST("/login", d.Controller.Login)
	api.POST("/refresh", d.Controller.Refresh)
	api.POST("/logout", d.Controller.Logout)

	api.GET("/me", d.Auth, d.Controller.Me)
}
