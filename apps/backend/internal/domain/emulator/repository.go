package emulator

import "context"

type Repository interface {
	Create(ctx context.Context, e *Emulator) error
	GetByID(ctx context.Context, id string) (*Emulator, error)
	GetByAVDName(ctx context.Context, avdName string) (*Emulator, error)
	List(ctx context.Context) ([]*Emulator, error)
	ListByStatus(ctx context.Context, status Status) ([]*Emulator, error)
	Update(ctx context.Context, e *Emulator) error
	UpdateStatus(ctx context.Context, id string, status Status) error
	Delete(ctx context.Context, id string) error
}
