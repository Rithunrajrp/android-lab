package sqlite

import (
	"context"
	"strings"
	"time"

	apperrors "github.com/greenbotz/android-lab/pkg/errors"
	"github.com/greenbotz/android-lab/internal/domain/profile"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type profileRepository struct {
	db *gorm.DB
}

func NewProfileRepository(db *gorm.DB) profile.Repository {
	return &profileRepository{db: db}
}

func (r *profileRepository) Create(ctx context.Context, p *profile.DeviceProfile) error {
	if p.ID == "" {
		p.ID = uuid.NewString() // safety net — ID should be set by the service layer
	}
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now

	m := toProfileModel(p)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return apperrors.AlreadyExists("device profile", p.Name)
		}
		return apperrors.Wrap(apperrors.CodeInternal, "creating device profile", err)
	}
	return nil
}

func (r *profileRepository) GetByID(ctx context.Context, id string) (*profile.DeviceProfile, error) {
	var m DeviceProfileModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, apperrors.NotFound("device profile", id)
	}
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "fetching device profile", err)
	}
	return fromProfileModel(&m), nil
}

func (r *profileRepository) List(ctx context.Context) ([]*profile.DeviceProfile, error) {
	var models []DeviceProfileModel
	if err := r.db.WithContext(ctx).Order("is_default DESC, name ASC").Find(&models).Error; err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "listing device profiles", err)
	}
	out := make([]*profile.DeviceProfile, len(models))
	for i, m := range models {
		m := m
		out[i] = fromProfileModel(&m)
	}
	return out, nil
}

func (r *profileRepository) Update(ctx context.Context, p *profile.DeviceProfile) error {
	p.UpdatedAt = time.Now()
	m := toProfileModel(p)
	result := r.db.WithContext(ctx).Save(m)
	if result.Error != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "updating device profile", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NotFound("device profile", p.ID)
	}
	return nil
}

func (r *profileRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&DeviceProfileModel{}, "id = ?", id)
	if result.Error != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "deleting device profile", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NotFound("device profile", id)
	}
	return nil
}

func (r *profileRepository) SeedDefaults(ctx context.Context) error {
	var count int64
	r.db.WithContext(ctx).Model(&DeviceProfileModel{}).Where("is_default = ?", true).Count(&count)
	if count > 0 {
		return nil // already seeded
	}

	defaults := profile.DefaultProfiles()
	for _, p := range defaults {
		p.ID = uuid.NewString()
		if err := r.Create(ctx, p); err != nil && !apperrors.IsConflict(err) {
			return err
		}
	}
	return nil
}

// ─── Mappers ───────────────────────────────────────────────────────────────

func toProfileModel(p *profile.DeviceProfile) *DeviceProfileModel {
	return &DeviceProfileModel{
		ID:                 p.ID,
		Name:               p.Name,
		Manufacturer:       p.Manufacturer,
		ResolutionWidth:    p.ResolutionWidth,
		ResolutionHeight:   p.ResolutionHeight,
		Density:            p.Density,
		RAM:                p.RAM,
		Storage:            p.Storage,
		AndroidVersion:     p.AndroidVersion,
		APILevel:           p.APILevel,
		CPUCores:           p.CPUCores,
		HasNotch:           p.HasNotch,
		NotchType:          p.NotchType,
		OrientationSupport: strings.Join(p.OrientationSupport, ","),
		IsDefault:          p.IsDefault,
		CreatedAt:          p.CreatedAt,
		UpdatedAt:          p.UpdatedAt,
	}
}

func fromProfileModel(m *DeviceProfileModel) *profile.DeviceProfile {
	orientations := []string{}
	if m.OrientationSupport != "" {
		orientations = strings.Split(m.OrientationSupport, ",")
	}
	return &profile.DeviceProfile{
		ID:                 m.ID,
		Name:               m.Name,
		Manufacturer:       m.Manufacturer,
		ResolutionWidth:    m.ResolutionWidth,
		ResolutionHeight:   m.ResolutionHeight,
		Density:            m.Density,
		RAM:                m.RAM,
		Storage:            m.Storage,
		AndroidVersion:     m.AndroidVersion,
		APILevel:           m.APILevel,
		CPUCores:           m.CPUCores,
		HasNotch:           m.HasNotch,
		NotchType:          m.NotchType,
		OrientationSupport: orientations,
		IsDefault:          m.IsDefault,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
	}
}
