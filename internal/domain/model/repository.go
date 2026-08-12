package model

import "context"

type Repository interface {
	Create(ctx context.Context, m *Model) error
	GetByID(ctx context.Context, id string) (*Model, error)
	GetByAlias(ctx context.Context, alias string) ([]*Model, error)
	List(ctx context.Context) ([]*Model, error)
	Update(ctx context.Context, m *Model) error
	Delete(ctx context.Context, id string) error
}
