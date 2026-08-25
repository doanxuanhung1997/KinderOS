package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kinderos/internal/domain"
	"kinderos/internal/domain/school"
	"kinderos/internal/infrastructure/database"
)

// SchoolRepository implements school.Repository.
type SchoolRepository struct {
	pool *pgxpool.Pool
}

// NewSchoolRepository builds the school repository.
func NewSchoolRepository(pool *pgxpool.Pool) *SchoolRepository {
	return &SchoolRepository{pool: pool}
}

const schoolColumns = `
	id, name, coalesce(logo_url,''), coalesce(address,''), coalesce(hotline,''),
	coalesce(website_url,''), coalesce(facebook_url,''), coalesce(bank_name,''),
	coalesce(bank_account_name,''), coalesce(bank_account_number,''),
	coalesce(transfer_note_template,''), coalesce(timezone,'Asia/Ho_Chi_Minh'),
	status, created_at, updated_at`

func scanSchool(row pgx.Row) (*school.School, error) {
	var s school.School
	err := row.Scan(
		&s.ID, &s.Name, &s.LogoURL, &s.Address, &s.Hotline,
		&s.WebsiteURL, &s.FacebookURL, &s.BankName,
		&s.BankAccountName, &s.BankAccountNumber,
		&s.TransferNoteTmpl, &s.Timezone,
		&s.Status, &s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// GetByID returns the school by id.
func (r *SchoolRepository) GetByID(ctx context.Context, schoolID string) (*school.School, error) {
	q := `SELECT ` + schoolColumns + ` FROM schools WHERE id = $1`
	return scanSchool(database.FromContext(ctx, r.pool).QueryRow(ctx, q, schoolID))
}

// Update applies a partial update using COALESCE so nil fields are unchanged,
// then returns the updated row.
func (r *SchoolRepository) Update(ctx context.Context, schoolID string, in school.UpdateInput) (*school.School, error) {
	q := `
		UPDATE schools SET
			name                   = coalesce($2, name),
			logo_url               = coalesce($3, logo_url),
			address                = coalesce($4, address),
			hotline                = coalesce($5, hotline),
			website_url            = coalesce($6, website_url),
			facebook_url           = coalesce($7, facebook_url),
			bank_name              = coalesce($8, bank_name),
			bank_account_name      = coalesce($9, bank_account_name),
			bank_account_number    = coalesce($10, bank_account_number),
			transfer_note_template = coalesce($11, transfer_note_template),
			timezone               = coalesce($12, timezone),
			updated_at             = now()
		WHERE id = $1
		RETURNING ` + schoolColumns

	return scanSchool(database.FromContext(ctx, r.pool).QueryRow(ctx, q,
		schoolID, in.Name, in.LogoURL, in.Address, in.Hotline,
		in.WebsiteURL, in.FacebookURL, in.BankName,
		in.BankAccountName, in.BankAccountNumber,
		in.TransferNoteTmpl, in.Timezone,
	))
}
