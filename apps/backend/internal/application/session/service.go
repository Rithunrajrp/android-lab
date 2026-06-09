package session

import (
	"context"

	"go.uber.org/zap"

	"github.com/greenbotz/android-lab/internal/domain/session"
)

// Service handles session query use cases.
type Service struct {
	repo session.Repository
	log  *zap.Logger
}

func NewService(repo session.Repository, log *zap.Logger) *Service {
	return &Service{repo: repo, log: log.Named("session.service")}
}

func (s *Service) List(ctx context.Context, emulatorID string) ([]*session.Session, error) {
	return s.repo.List(ctx, emulatorID)
}

func (s *Service) GetByID(ctx context.Context, id string) (*session.Session, error) {
	return s.repo.GetByID(ctx, id)
}
