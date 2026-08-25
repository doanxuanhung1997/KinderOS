// Package web_api holds HTTP controllers for the Website Admin client
// (owner/admin). Controllers only do HTTP: parse, validate, call the shared
// service, map result/error to a web-specific DTO (architecture Rule 1/7).
package web_api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"kinderos/internal/appctx"
	"kinderos/internal/domain/school"
	"kinderos/internal/httpx"
)

// SchoolController exposes the current-school profile endpoints.
type SchoolController struct {
	svc *school.Service
}

// NewSchoolController wires the controller.
func NewSchoolController(svc *school.Service) *SchoolController {
	return &SchoolController{svc: svc}
}

// schoolResponse is the web-facing DTO (separate from the domain model, §19).
type schoolResponse struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	LogoURL           string `json:"logo_url"`
	Address           string `json:"address"`
	Hotline           string `json:"hotline"`
	WebsiteURL        string `json:"website_url"`
	FacebookURL       string `json:"facebook_url"`
	BankName          string `json:"bank_name"`
	BankAccountName   string `json:"bank_account_name"`
	BankAccountNumber string `json:"bank_account_number"`
	TransferNoteTmpl  string `json:"transfer_note_template"`
	Timezone          string `json:"timezone"`
	Status            string `json:"status"`
}

func toSchoolResponse(s *school.School) schoolResponse {
	return schoolResponse{
		ID: s.ID, Name: s.Name, LogoURL: s.LogoURL, Address: s.Address,
		Hotline: s.Hotline, WebsiteURL: s.WebsiteURL, FacebookURL: s.FacebookURL,
		BankName: s.BankName, BankAccountName: s.BankAccountName,
		BankAccountNumber: s.BankAccountNumber, TransferNoteTmpl: s.TransferNoteTmpl,
		Timezone: s.Timezone, Status: s.Status,
	}
}

// Get handles GET /web-api/v1/school.
func (c *SchoolController) Get(ctx *gin.Context) {
	s, err := c.svc.GetByID(ctx.Request.Context(), appctx.SchoolID(ctx.Request.Context()))
	if err != nil {
		httpx.Error(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, toSchoolResponse(s))
}

// updateSchoolRequest is the PATCH body; pointer fields make it a partial update.
type updateSchoolRequest struct {
	Name              *string `json:"name"`
	LogoURL           *string `json:"logo_url"`
	Address           *string `json:"address"`
	Hotline           *string `json:"hotline"`
	WebsiteURL        *string `json:"website_url"`
	FacebookURL       *string `json:"facebook_url"`
	BankName          *string `json:"bank_name"`
	BankAccountName   *string `json:"bank_account_name"`
	BankAccountNumber *string `json:"bank_account_number"`
	TransferNoteTmpl  *string `json:"transfer_note_template"`
	Timezone          *string `json:"timezone"`
}

// Update handles PATCH /web-api/v1/school.
func (c *SchoolController) Update(ctx *gin.Context) {
	var req updateSchoolRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		httpx.ValidationError(ctx, []httpx.FieldError{{Field: "body", Message: err.Error()}})
		return
	}

	rc := ctx.Request.Context()
	s, err := c.svc.Update(rc, appctx.SchoolID(rc), school.UpdateInput{
		Name: req.Name, LogoURL: req.LogoURL, Address: req.Address,
		Hotline: req.Hotline, WebsiteURL: req.WebsiteURL, FacebookURL: req.FacebookURL,
		BankName: req.BankName, BankAccountName: req.BankAccountName,
		BankAccountNumber: req.BankAccountNumber, TransferNoteTmpl: req.TransferNoteTmpl,
		Timezone: req.Timezone,
	})
	if err != nil {
		httpx.Error(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, toSchoolResponse(s))
}
