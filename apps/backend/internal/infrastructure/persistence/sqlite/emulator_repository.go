package sqlite

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/greenbotz/android-lab/internal/domain/emulator"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

type emulatorRepository struct {
	db *gorm.DB
}

func NewEmulatorRepository(db *gorm.DB) emulator.Repository {
	return &emulatorRepository{db: db}
}

func (r *emulatorRepository) Create(ctx context.Context, e *emulator.Emulator) error {
	if e.ID == "" {
		e.ID = uuid.NewString()
	}
	now := time.Now()
	e.CreatedAt = now
	e.UpdatedAt = now

	m := toEmulatorModel(e)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "creating emulator", err)
	}
	return nil
}

func (r *emulatorRepository) GetByID(ctx context.Context, id string) (*emulator.Emulator, error) {
	var m EmulatorModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("emulator", id)
		}
		return nil, apperrors.Wrap(apperrors.CodeInternal, "fetching emulator", err)
	}
	return fromEmulatorModel(&m), nil
}

func (r *emulatorRepository) GetByAVDName(ctx context.Context, avdName string) (*emulator.Emulator, error) {
	var m EmulatorModel
	if err := r.db.WithContext(ctx).First(&m, "avd_name = ?", avdName).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("emulator", avdName)
		}
		return nil, apperrors.Wrap(apperrors.CodeInternal, "fetching emulator by AVD name", err)
	}
	return fromEmulatorModel(&m), nil
}

func (r *emulatorRepository) List(ctx context.Context) ([]*emulator.Emulator, error) {
	var models []EmulatorModel
	if err := r.db.WithContext(ctx).Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "listing emulators", err)
	}
	out := make([]*emulator.Emulator, len(models))
	for i, m := range models {
		m := m
		out[i] = fromEmulatorModel(&m)
	}
	return out, nil
}

func (r *emulatorRepository) ListByStatus(ctx context.Context, status emulator.Status) ([]*emulator.Emulator, error) {
	var models []EmulatorModel
	if err := r.db.WithContext(ctx).Where("status = ?", string(status)).Find(&models).Error; err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "listing emulators by status", err)
	}
	out := make([]*emulator.Emulator, len(models))
	for i, m := range models {
		m := m
		out[i] = fromEmulatorModel(&m)
	}
	return out, nil
}

func (r *emulatorRepository) Update(ctx context.Context, e *emulator.Emulator) error {
	e.UpdatedAt = time.Now()
	m := toEmulatorModel(e)
	if err := r.db.WithContext(ctx).Save(m).Error; err != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "updating emulator", err)
	}
	return nil
}

func (r *emulatorRepository) UpdateStatus(ctx context.Context, id string, status emulator.Status) error {
	result := r.db.WithContext(ctx).Model(&EmulatorModel{}).
		Where("id = ?", id).
		Updates(map[string]any{"status": string(status), "updated_at": time.Now()})
	if result.Error != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "updating emulator status", result.Error)
	}
	return nil
}

func (r *emulatorRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&EmulatorModel{}, "id = ?", id)
	if result.Error != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "deleting emulator", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NotFound("emulator", id)
	}
	return nil
}

func toEmulatorModel(e *emulator.Emulator) *EmulatorModel {
	return &EmulatorModel{
		ID:          e.ID,
		ProfileID:   e.ProfileID,
		Name:        e.Name,
		AVDName:     e.AVDName,
		SystemImage: e.SystemImage,
		Status:      string(e.Status),
		SerialID:    e.SerialID,
		ADBPort:     e.ADBPort,
		ConsolePort: e.ConsolePort,
		GRPCPort:    e.GRPCPort,
		ProcessID:   e.ProcessID,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func fromEmulatorModel(m *EmulatorModel) *emulator.Emulator {
	return &emulator.Emulator{
		ID:          m.ID,
		ProfileID:   m.ProfileID,
		Name:        m.Name,
		AVDName:     m.AVDName,
		SystemImage: m.SystemImage,
		Status:      emulator.Status(m.Status),
		SerialID:    m.SerialID,
		ADBPort:     m.ADBPort,
		ConsolePort: m.ConsolePort,
		GRPCPort:    m.GRPCPort,
		ProcessID:   m.ProcessID,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
