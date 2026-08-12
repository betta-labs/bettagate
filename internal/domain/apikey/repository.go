package apikey

import "context"

type Repository interface {
	Create(ctx context.Context, key *APIKey) error
	GetByHash(ctx context.Context, hash string) (*APIKey, error)
	GetByID(ctx context.Context, id string) (*APIKey, error)
	ListByOrgID(ctx context.Context, orgID string) ([]*APIKey, error)
	Revoke(ctx context.Context, id string) error
}
