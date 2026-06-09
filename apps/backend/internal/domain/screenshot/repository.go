package screenshot

import "context"

type Repository interface {
	Create(ctx context.Context, s *Screenshot) error
	GetByID(ctx context.Context, id string) (*Screenshot, error)
	ListByEmulator(ctx context.Context, emulatorID string) ([]*Screenshot, error)
	Delete(ctx context.Context, id string) error
}
