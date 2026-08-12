package application

import "context"

type Repository interface {
	Create(ctx context.Context, app *Application) error
	GetByID(ctx context.Context, id string) (*Application, error)
	ListByOrgID(ctx context.Context, orgID string) ([]*Application, error)
	Update(ctx context.Context, app *Application) error
	Delete(ctx context.Context, id string) error
}
