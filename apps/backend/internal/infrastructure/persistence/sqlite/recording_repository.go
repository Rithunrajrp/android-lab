package sqlite

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/greenbotz/android-lab/internal/domain/recording"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

type recordingRepository struct{ db *gorm.DB }

func NewRecordingRepository(db *gorm.DB) recording.Repository {
	return &recordingRepository{db: db}
}

func (r *recordingRepository) Create(ctx context.Context, rec *recording.Recording) error {
	m := toRecordingModel(rec)
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *recordingRepository) Update(ctx context.Context, rec *recording.Recording) error {
	m := toRecordingModel(rec)
	return r.db.WithContext(ctx).Save(m).Error
}

func (r *recordingRepository) GetByID(ctx context.Context, id string) (*recording.Recording, error) {
	var m RecordingModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("recording", id)
		}
		return nil, err
	}
	return fromRecordingModel(&m), nil
}

func (r *recordingRepository) ListByEmulator(ctx context.Context, emulatorID string) ([]*recording.Recording, error) {
	var models []RecordingModel
	if err := r.db.WithContext(ctx).
		Where("emulator_id = ?", emulatorID).
		Order("started_at DESC").
		Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]*recording.Recording, len(models))
	for i, m := range models {
		result[i] = fromRecordingModel(&m)
	}
	return result, nil
}

func (r *recordingRepository) GetActiveByEmulator(ctx context.Context, emulatorID string) (*recording.Recording, error) {
	var m RecordingModel
	if err := r.db.WithContext(ctx).
		Where("emulator_id = ? AND status = ?", emulatorID, string(recording.StatusRecording)).
		First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("active recording", emulatorID)
		}
		return nil, err
	}
	return fromRecordingModel(&m), nil
}

func (r *recordingRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&RecordingModel{}, "id = ?", id).Error
}

func toRecordingModel(rec *recording.Recording) *RecordingModel {
	return &RecordingModel{
		ID:          rec.ID,
		EmulatorID:  rec.EmulatorID,
		SessionID:   rec.SessionID,
		Status:      string(rec.Status),
		FilePath:    rec.FilePath,
		Filename:    rec.Filename,
		SizeBytes:   rec.SizeBytes,
		DurationSec: rec.DurationSec,
		RemotePath:  rec.RemotePath,
		StartedAt:   rec.StartedAt,
		StoppedAt:   rec.StoppedAt,
		CreatedAt:   rec.CreatedAt,
	}
}

func fromRecordingModel(m *RecordingModel) *recording.Recording {
	return &recording.Recording{
		ID:          m.ID,
		EmulatorID:  m.EmulatorID,
		SessionID:   m.SessionID,
		Status:      recording.Status(m.Status),
		FilePath:    m.FilePath,
		Filename:    m.Filename,
		SizeBytes:   m.SizeBytes,
		DurationSec: m.DurationSec,
		RemotePath:  m.RemotePath,
		StartedAt:   m.StartedAt,
		StoppedAt:   m.StoppedAt,
		CreatedAt:   m.CreatedAt,
	}
}

// ensure time zero is handled
var _ = time.Time{}
