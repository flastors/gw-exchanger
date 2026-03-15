package storages

import "context"

type Repository interface {
	GetAll(ctx context.Context) ([]*Currency, error)
	GetByCode(ctx context.Context, code string) (*Currency, error)
}
