package session

import "context"

type Repository interface {
	Create(ctx context.Context, s *Session) error
	GetByID(ctx context.Context, id string) (*Session, error)
	GetActiveByEmulator(ctx context.Context, emulatorID string) (*Session, error)
	List(ctx context.Context, emulatorID string) ([]*Session, error)
	Update(ctx context.Context, s *Session) error
}
