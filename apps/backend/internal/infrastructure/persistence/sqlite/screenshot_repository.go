package sqlite

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/greenbotz/android-lab/internal/domain/screenshot"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

type screenshotRepository struct{ db *gorm.DB }

func NewScreenshotRepository(db *gorm.DB) screenshot.Repository {
	return &screenshotRepository{db: db}
}

func (r *screenshotRepository) Create(ctx context.Context, s *screenshot.Screenshot) error {
	m := toScreenshotModel(s)
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *screenshotRepository) GetByID(ctx context.Context, id string) (*screenshot.Screenshot, error) {
	var m ScreenshotModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("screenshot", id)
		}
		return nil, err
	}
	return fromScreenshotModel(&m), nil
}

func (r *screenshotRepository) ListByEmulator(ctx context.Context, emulatorID string) ([]*screenshot.Screenshot, error) {
	var models []ScreenshotModel
	if err := r.db.WithContext(ctx).
		Where("emulator_id = ?", emulatorID).
		Order("created_at DESC").
		Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]*screenshot.Screenshot, len(models))
	for i, m := range models {
		result[i] = fromScreenshotModel(&m)
	}
	return result, nil
}

func (r *screenshotRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&ScreenshotModel{}, "id = ?", id).Error
}

func toScreenshotModel(s *screenshot.Screenshot) *ScreenshotModel {
	return &ScreenshotModel{
		ID:         s.ID,
		EmulatorID: s.EmulatorID,
		SessionID:  s.SessionID,
		FilePath:   s.FilePath,
		Filename:   s.Filename,
		SizeBytes:  s.SizeBytes,
		CreatedAt:  s.CreatedAt,
	}
}

func fromScreenshotModel(m *ScreenshotModel) *screenshot.Screenshot {
	return &screenshot.Screenshot{
		ID:         m.ID,
		EmulatorID: m.EmulatorID,
		SessionID:  m.SessionID,
		FilePath:   m.FilePath,
		Filename:   m.Filename,
		SizeBytes:  m.SizeBytes,
		CreatedAt:  m.CreatedAt,
	}
}
