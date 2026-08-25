// Package school is the reference vertical slice: model + Repository interface
// + Service. It demonstrates the layering every other domain follows
// (Controller -> Service -> Repository interface -> postgres implementation).
package school

import "time"

// School is the tenant root (06-database.md §4.1). Timezone is the business-day
// anchor for shared date data (ADR-012, layer 2).
type School struct {
	ID                string
	Name              string
	LogoURL           string
	Address           string
	Hotline           string
	WebsiteURL        string
	FacebookURL       string
	BankName          string
	BankAccountName   string
	BankAccountNumber string
	TransferNoteTmpl  string
	Timezone          string
	Status            string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// UpdateInput is a partial-update payload; nil fields are left unchanged.
type UpdateInput struct {
	Name              *string
	LogoURL           *string
	Address           *string
	Hotline           *string
	WebsiteURL        *string
	FacebookURL       *string
	BankName          *string
	BankAccountName   *string
	BankAccountNumber *string
	TransferNoteTmpl  *string
	Timezone          *string
}
