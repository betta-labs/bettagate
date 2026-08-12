package postgres

import (
	"context"
	"database/sql"

	"github.com/betta-labs/bettagate/internal/domain/organization"
)

type OrganizationRepo struct {
	db *sql.DB
}

func NewOrganizationRepo(db *sql.DB) *OrganizationRepo {
	return &OrganizationRepo{db: db}
}

func (r *OrganizationRepo) Create(ctx context.Context, org *organization.Organization) error {
	return nil
}

func (r *OrganizationRepo) GetByID(ctx context.Context, id string) (*organization.Organization, error) {
	return nil, nil
}

func (r *OrganizationRepo) Update(ctx context.Context, org *organization.Organization) error {
	return nil
}

func (r *OrganizationRepo) Delete(ctx context.Context, id string) error {
	return nil
}
