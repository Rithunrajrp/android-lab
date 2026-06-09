package profile

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/greenbotz/android-lab/internal/domain/profile"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

// CreateProfileRequest is the DTO for profile creation.
type CreateProfileRequest struct {
	Name               string   `json:"name"`
	Manufacturer       string   `json:"manufacturer"`
	ResolutionWidth    int      `json:"resolution_width"`
	ResolutionHeight   int      `json:"resolution_height"`
	Density            int      `json:"density"`
	RAM                int      `json:"ram"`
	Storage            int      `json:"storage"`
	AndroidVersion     string   `json:"android_version"`
	APILevel           int      `json:"api_level"`
	CPUCores           int      `json:"cpu_cores"`
	HasNotch           bool     `json:"has_notch"`
	NotchType          string   `json:"notch_type,omitempty"`
	OrientationSupport []string `json:"orientation_support"`
}

// UpdateProfileRequest is the DTO for profile updates.
type UpdateProfileRequest = CreateProfileRequest

// Service handles device profile use cases.
type Service struct {
	repo profile.Repository
	log  *zap.Logger
}

func NewService(repo profile.Repository, log *zap.Logger) *Service {
	return &Service{repo: repo, log: log.Named("profile.service")}
}

func (s *Service) Create(ctx context.Context, req *CreateProfileRequest) (*profile.DeviceProfile, error) {
	p := &profile.DeviceProfile{
		ID:                 uuid.NewString(),
		Name:               strings.TrimSpace(req.Name),
		Manufacturer:       strings.TrimSpace(req.Manufacturer),
		ResolutionWidth:    req.ResolutionWidth,
		ResolutionHeight:   req.ResolutionHeight,
		Density:            req.Density,
		RAM:                req.RAM,
		Storage:            req.Storage,
		AndroidVersion:     req.AndroidVersion,
		APILevel:           req.APILevel,
		CPUCores:           req.CPUCores,
		HasNotch:           req.HasNotch,
		NotchType:          req.NotchType,
		OrientationSupport: req.OrientationSupport,
		IsDefault:          false,
	}

	if errs := p.Validate(); len(errs) > 0 {
		return nil, apperrors.InvalidInput("device profile", strings.Join(errs, "; "))
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}

	s.log.Info("device profile created", zap.String("id", p.ID), zap.String("name", p.Name))
	return p, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*profile.DeviceProfile, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]*profile.DeviceProfile, error) {
	return s.repo.List(ctx)
}

func (s *Service) Update(ctx context.Context, id string, req *UpdateProfileRequest) (*profile.DeviceProfile, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing.IsDefault {
		return nil, apperrors.New(apperrors.CodeConflict, "cannot modify a built-in default profile")
	}

	existing.Name = strings.TrimSpace(req.Name)
	existing.Manufacturer = strings.TrimSpace(req.Manufacturer)
	existing.ResolutionWidth = req.ResolutionWidth
	existing.ResolutionHeight = req.ResolutionHeight
	existing.Density = req.Density
	existing.RAM = req.RAM
	existing.Storage = req.Storage
	existing.AndroidVersion = req.AndroidVersion
	existing.APILevel = req.APILevel
	existing.CPUCores = req.CPUCores
	existing.HasNotch = req.HasNotch
	existing.NotchType = req.NotchType
	existing.OrientationSupport = req.OrientationSupport

	if errs := existing.Validate(); len(errs) > 0 {
		return nil, apperrors.InvalidInput("device profile", strings.Join(errs, "; "))
	}

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.IsDefault {
		return apperrors.New(apperrors.CodeConflict, "cannot delete a built-in default profile")
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) SeedDefaults(ctx context.Context) error {
	return s.repo.SeedDefaults(ctx)
}
