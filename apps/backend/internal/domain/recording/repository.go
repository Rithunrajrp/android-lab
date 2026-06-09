package recording

import "context"

type Repository interface {
	Create(ctx context.Context, r *Recording) error
	Update(ctx context.Context, r *Recording) error
	GetByID(ctx context.Context, id string) (*Recording, error)
	ListByEmulator(ctx context.Context, emulatorID string) ([]*Recording, error)
	GetActiveByEmulator(ctx context.Context, emulatorID string) (*Recording, error)
	Delete(ctx context.Context, id string) error
}
