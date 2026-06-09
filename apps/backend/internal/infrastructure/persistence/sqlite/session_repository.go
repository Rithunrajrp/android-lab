package sqlite

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/greenbotz/android-lab/internal/domain/session"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

type sessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) session.Repository {
	return &sessionRepository{db: db}
}

func (r *sessionRepository) Create(ctx context.Context, s *session.Session) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	now := time.Now()
	s.CreatedAt = now
	s.UpdatedAt = now

	m := &SessionModel{
		ID:         s.ID,
		EmulatorID: s.EmulatorID,
		Status:     string(s.Status),
		StartedAt:  s.StartedAt,
		StoppedAt:  s.StoppedAt,
		CreatedAt:  s.CreatedAt,
		UpdatedAt:  s.UpdatedAt,
	}
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *sessionRepository) GetByID(ctx context.Context, id string) (*session.Session, error) {
	var m SessionModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("session", id)
		}
		return nil, apperrors.Wrap(apperrors.CodeInternal, "fetching session", err)
	}
	return fromSessionModel(&m), nil
}

func (r *sessionRepository) GetActiveByEmulator(ctx context.Context, emulatorID string) (*session.Session, error) {
	var m SessionModel
	err := r.db.WithContext(ctx).
		Where("emulator_id = ? AND status = ?", emulatorID, string(session.StatusActive)).
		First(&m).Error
	if err == gorm.ErrRecordNotFound {
		return nil, apperrors.NotFound("active session", emulatorID)
	}
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "fetching active session", err)
	}
	return fromSessionModel(&m), nil
}

func (r *sessionRepository) List(ctx context.Context, emulatorID string) ([]*session.Session, error) {
	var models []SessionModel
	q := r.db.WithContext(ctx).Order("created_at DESC")
	if emulatorID != "" {
		q = q.Where("emulator_id = ?", emulatorID)
	}
	if err := q.Find(&models).Error; err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "listing sessions", err)
	}
	out := make([]*session.Session, len(models))
	for i, m := range models {
		m := m
		out[i] = fromSessionModel(&m)
	}
	return out, nil
}

func (r *sessionRepository) Update(ctx context.Context, s *session.Session) error {
	s.UpdatedAt = time.Now()
	m := &SessionModel{
		ID:          s.ID,
		EmulatorID:  s.EmulatorID,
		Status:      string(s.Status),
		StartedAt:   s.StartedAt,
		StoppedAt:   s.StoppedAt,
		DurationSec: s.DurationSec,
		UpdatedAt:   s.UpdatedAt,
	}
	return r.db.WithContext(ctx).Save(m).Error
}

func fromSessionModel(m *SessionModel) *session.Session {
	return &session.Session{
		ID:          m.ID,
		EmulatorID:  m.EmulatorID,
		Status:      session.Status(m.Status),
		StartedAt:   m.StartedAt,
		StoppedAt:   m.StoppedAt,
		DurationSec: m.DurationSec,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
