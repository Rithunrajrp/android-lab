package sqlite

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/greenbotz/android-lab/internal/domain/device"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
	"gorm.io/gorm"
)

type deviceRepository struct {
	db *gorm.DB
}

func NewDeviceRepository(db *gorm.DB) device.Repository {
	return &deviceRepository{db: db}
}

func (r *deviceRepository) Create(ctx context.Context, d *device.Device) error {
	if d.ID == "" {
		d.ID = uuid.NewString() // safety net — ID should be set by the service layer
	}
	now := time.Now()
	d.CreatedAt = now
	d.UpdatedAt = now

	m := toDeviceModel(d)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return apperrors.AlreadyExists("device", d.Name)
		}
		return apperrors.Wrap(apperrors.CodeInternal, "creating device", err)
	}
	return nil
}

func (r *deviceRepository) GetByID(ctx context.Context, id string) (*device.Device, error) {
	var m DeviceModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, apperrors.NotFound("device", id)
	}
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "fetching device", err)
	}
	return fromDeviceModel(&m), nil
}

func (r *deviceRepository) List(ctx context.Context) ([]*device.Device, error) {
	var models []DeviceModel
	if err := r.db.WithContext(ctx).Order("name ASC").Find(&models).Error; err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "listing devices", err)
	}
	out := make([]*device.Device, len(models))
	for i, m := range models {
		m := m
		out[i] = fromDeviceModel(&m)
	}
	return out, nil
}

func (r *deviceRepository) Update(ctx context.Context, d *device.Device) error {
	d.UpdatedAt = time.Now()
	m := toDeviceModel(d)
	res := r.db.WithContext(ctx).Model(&DeviceModel{}).Where("id = ?", d.ID).Updates(m)
	if res.Error != nil {
		return apperrors.Wrap(apperrors.CodeInternal, "updating device", res.Error)
	}
	if res.RowsAffected == 0 {
		return apperrors.NotFound("device", d.ID)
	}
	return nil
}

// ─── Mappers ───────────────────────────────────────────────────────────────

func toDeviceModel(d *device.Device) *DeviceModel {
	return &DeviceModel{
		ID:                  d.ID,
		ProfileID:           d.ProfileID,
		Name:                d.Name,
		Manufacturer:        d.Manufacturer,
		ModelCode:           d.ModelCode,
		ResolutionWidth:     d.ResolutionWidth,
		ResolutionHeight:    d.ResolutionHeight,
		Density:             d.Density,
		RAM:                 d.RAM,
		Storage:             d.Storage,
		AndroidVersion:      d.AndroidVersion,
		APILevel:            d.APILevel,
		CPUCores:            d.CPUCores,
		HasNotch:            d.HasNotch,
		NotchType:           d.NotchType,
		OrientationSupport:  strings.Join(d.OrientationSupport, ","),
		Chipset:             d.Chipset,
		GPU:                 d.GPU,
		BatteryMAH:          d.BatteryMAH,
		ChargingWatts:       d.ChargingWatts,
		DisplaySizeInches:   d.DisplaySizeInches,
		DisplayType:         d.DisplayType,
		RefreshRateHz:       d.RefreshRateHz,
		PeakBrightnessNits:  d.PeakBrightnessNits,
		CameraRearMain:      d.CameraRearMain,
		CameraRearUltrawide: d.CameraRearUltrawide,
		CameraRearMacro:     d.CameraRearMacro,
		CameraFront:         d.CameraFront,
		VideoModes:          strings.Join(d.VideoModes, ","),
		CameraBackMode:      d.CameraBackMode,
		CameraFrontMode:     d.CameraFrontMode,
		IPRating:            d.IPRating,
		WeightGrams:         d.WeightGrams,
		ReleaseYear:         d.ReleaseYear,
		OneUIVersion:        d.OneUIVersion,
		Description:         d.Description,
		IsReplica:           d.IsReplica,
		CreatedAt:           d.CreatedAt,
		UpdatedAt:           d.UpdatedAt,
	}
}

func fromDeviceModel(m *DeviceModel) *device.Device {
	orientations := []string{}
	if m.OrientationSupport != "" {
		orientations = strings.Split(m.OrientationSupport, ",")
	}
	videoModes := []string{}
	if m.VideoModes != "" {
		videoModes = strings.Split(m.VideoModes, ",")
	}
	return &device.Device{
		ID:                  m.ID,
		ProfileID:           m.ProfileID,
		Name:                m.Name,
		Manufacturer:        m.Manufacturer,
		ModelCode:           m.ModelCode,
		ResolutionWidth:     m.ResolutionWidth,
		ResolutionHeight:    m.ResolutionHeight,
		Density:             m.Density,
		RAM:                 m.RAM,
		Storage:             m.Storage,
		AndroidVersion:      m.AndroidVersion,
		APILevel:            m.APILevel,
		CPUCores:            m.CPUCores,
		HasNotch:            m.HasNotch,
		NotchType:           m.NotchType,
		OrientationSupport:  orientations,
		Chipset:             m.Chipset,
		GPU:                 m.GPU,
		BatteryMAH:          m.BatteryMAH,
		ChargingWatts:       m.ChargingWatts,
		DisplaySizeInches:   m.DisplaySizeInches,
		DisplayType:         m.DisplayType,
		RefreshRateHz:       m.RefreshRateHz,
		PeakBrightnessNits:  m.PeakBrightnessNits,
		CameraRearMain:      m.CameraRearMain,
		CameraRearUltrawide: m.CameraRearUltrawide,
		CameraRearMacro:     m.CameraRearMacro,
		CameraFront:         m.CameraFront,
		VideoModes:          videoModes,
		CameraBackMode:      m.CameraBackMode,
		CameraFrontMode:     m.CameraFrontMode,
		IPRating:            m.IPRating,
		WeightGrams:         m.WeightGrams,
		ReleaseYear:         m.ReleaseYear,
		OneUIVersion:        m.OneUIVersion,
		Description:         m.Description,
		IsReplica:           m.IsReplica,
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt,
	}
}
