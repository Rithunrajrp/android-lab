package sqlite

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/greenbotz/android-lab/internal/domain/apk"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

type apkRepository struct {
	db *gorm.DB
}

func NewAPKRepository(db *gorm.DB) apk.Repository {
	return &apkRepository{db: db}
}

func (r *apkRepository) Create(ctx context.Context, a *apk.APK) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	now := time.Now()
	a.CreatedAt = now
	a.UpdatedAt = now

	m := &APKModel{
		ID:          a.ID,
		Filename:    a.Filename,
		FilePath:    a.FilePath,
		PackageName: a.PackageName,
		AppName:     a.AppName,
		VersionName: a.VersionName,
		VersionCode: a.VersionCode,
		MinSDK:      a.MinSDK,
		TargetSDK:   a.TargetSDK,
		SizeBytes:   a.SizeBytes,
		SHA256:      a.SHA256,
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "creating APK record", err)
	}
	return nil
}

func (r *apkRepository) GetByID(ctx context.Context, id string) (*apk.APK, error) {
	var m APKModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("apk", id)
		}
		return nil, apperrors.Wrap(apperrors.CodeInternal, "fetching APK", err)
	}
	return fromAPKModel(&m), nil
}

func (r *apkRepository) GetByPackageName(ctx context.Context, packageName string) (*apk.APK, error) {
	var m APKModel
	if err := r.db.WithContext(ctx).First(&m, "package_name = ?", packageName).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("apk", packageName)
		}
		return nil, apperrors.Wrap(apperrors.CodeInternal, "fetching APK by package name", err)
	}
	return fromAPKModel(&m), nil
}

func (r *apkRepository) List(ctx context.Context) ([]*apk.APK, error) {
	var models []APKModel
	if err := r.db.WithContext(ctx).Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "listing APKs", err)
	}
	out := make([]*apk.APK, len(models))
	for i, m := range models {
		m := m
		out[i] = fromAPKModel(&m)
	}
	return out, nil
}

func (r *apkRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&APKModel{}, "id = ?", id)
	if result.Error != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "deleting APK", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.NotFound("apk", id)
	}
	return nil
}

func (r *apkRepository) RecordInstallation(ctx context.Context, inst *apk.Installation) error {
	if inst.ID == "" {
		inst.ID = uuid.NewString()
	}
	m := &InstallationModel{
		ID:          inst.ID,
		APKID:       inst.APKID,
		EmulatorID:  inst.EmulatorID,
		InstalledAt: inst.InstalledAt,
	}
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *apkRepository) GetInstallations(ctx context.Context, emulatorID string) ([]*apk.Installation, error) {
	var models []InstallationModel
	if err := r.db.WithContext(ctx).
		Where("emulator_id = ? AND uninstalled_at IS NULL", emulatorID).
		Find(&models).Error; err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "fetching installations", err)
	}
	out := make([]*apk.Installation, len(models))
	for i, m := range models {
		out[i] = &apk.Installation{
			ID:          m.ID,
			APKID:       m.APKID,
			EmulatorID:  m.EmulatorID,
			InstalledAt: m.InstalledAt,
		}
	}
	return out, nil
}

func (r *apkRepository) MarkUninstalled(ctx context.Context, apkID, emulatorID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&InstallationModel{}).
		Where("apk_id = ? AND emulator_id = ? AND uninstalled_at IS NULL", apkID, emulatorID).
		Update("uninstalled_at", now).Error
}

func fromAPKModel(m *APKModel) *apk.APK {
	return &apk.APK{
		ID:          m.ID,
		Filename:    m.Filename,
		FilePath:    m.FilePath,
		PackageName: m.PackageName,
		AppName:     m.AppName,
		VersionName: m.VersionName,
		VersionCode: m.VersionCode,
		MinSDK:      m.MinSDK,
		TargetSDK:   m.TargetSDK,
		SizeBytes:   m.SizeBytes,
		SHA256:      m.SHA256,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
