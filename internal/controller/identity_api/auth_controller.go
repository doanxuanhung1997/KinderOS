package identity_api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"kinderos/internal/appctx"
	"kinderos/internal/domain/identity"
	"kinderos/internal/httpx"
)

// AuthController exposes the shared auth endpoints. Controllers only do HTTP:
// parse, validate, call the service, map result/error to a DTO (Rule 1/7).
type AuthController struct {
	svc *identity.AuthService
}

// NewAuthController wires the controller.
func NewAuthController(svc *identity.AuthService) *AuthController {
	return &AuthController{svc: svc}
}

// --- DTOs (07-api.md §2.1) --------------------------------------------------

type loginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type roleDTO struct {
	SchoolID   string `json:"school_id"`
	SchoolName string `json:"school_name"`
	Role       string `json:"role"`
}

type userDTO struct {
	ID       string    `json:"id"`
	FullName string    `json:"full_name"`
	Roles    []roleDTO `json:"roles"`
}

type loginResponse struct {
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
	User         userDTO `json:"user"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type refreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func toUserDTO(u *identity.AuthenticatedUser) userDTO {
	roles := make([]roleDTO, 0, len(u.Memberships))
	for _, m := range u.Memberships {
		roles = append(roles, roleDTO{
			SchoolID:   m.SchoolID,
			SchoolName: m.SchoolName,
			Role:       string(m.Role),
		})
	}
	return userDTO{ID: u.ID, FullName: u.FullName, Roles: roles}
}

// --- Handlers ---------------------------------------------------------------

// Login handles POST /identity-api/v1/login.
func (c *AuthController) Login(ctx *gin.Context) {
	var req loginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(ctx, []httpx.FieldError{{Field: "body", Message: err.Error()}})
		return
	}

	user, tokens, err := c.svc.Login(ctx.Request.Context(), req.Identifier, req.Password)
	if err != nil {
		httpx.Error(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, loginResponse{
		AccessToken:  tokens.Access,
		RefreshToken: tokens.Refresh,
		User:         toUserDTO(user),
	})
}

// Refresh handles POST /identity-api/v1/refresh.
func (c *AuthController) Refresh(ctx *gin.Context) {
	var req refreshRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(ctx, []httpx.FieldError{{Field: "body", Message: err.Error()}})
		return
	}

	tokens, err := c.svc.Refresh(ctx.Request.Context(), req.RefreshToken)
	if err != nil {
		httpx.Error(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, refreshResponse{
		AccessToken:  tokens.Access,
		RefreshToken: tokens.Refresh,
	})
}

// Me handles GET /identity-api/v1/me. The user id comes from the verified access
// token (Auth middleware); this returns the same user shape as login.
func (c *AuthController) Me(ctx *gin.Context) {
	rc := ctx.Request.Context()
	user, err := c.svc.Me(rc, appctx.UserID(rc))
	if err != nil {
		httpx.Error(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, toUserDTO(user))
}

// Logout handles POST /identity-api/v1/logout. Access tokens are stateless
// (ADR-009), so logout is a client-side token discard; the server just
// acknowledges. Refresh-token revocation lands with a token store later.
func (c *AuthController) Logout(ctx *gin.Context) {
	ctx.Status(http.StatusNoContent)
}
