package profile_test

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap/zaptest"

	profilesvc "github.com/greenbotz/android-lab/internal/application/profile"
	"github.com/greenbotz/android-lab/internal/domain/profile"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

// memProfileRepo is an in-memory repository for testing.
type memProfileRepo struct {
	data map[string]*profile.DeviceProfile
}

func newMemRepo() *memProfileRepo {
	return &memProfileRepo{data: make(map[string]*profile.DeviceProfile)}
}

func (r *memProfileRepo) Create(_ context.Context, p *profile.DeviceProfile) error {
	for _, existing := range r.data {
		if existing.Name == p.Name {
			return apperrors.AlreadyExists("device profile", p.Name)
		}
	}
	r.data[p.ID] = p
	return nil
}

func (r *memProfileRepo) GetByID(_ context.Context, id string) (*profile.DeviceProfile, error) {
	if p, ok := r.data[id]; ok {
		return p, nil
	}
	return nil, apperrors.NotFound("device profile", id)
}

func (r *memProfileRepo) List(_ context.Context) ([]*profile.DeviceProfile, error) {
	out := make([]*profile.DeviceProfile, 0, len(r.data))
	for _, p := range r.data {
		out = append(out, p)
	}
	return out, nil
}

func (r *memProfileRepo) Update(_ context.Context, p *profile.DeviceProfile) error {
	if _, ok := r.data[p.ID]; !ok {
		return apperrors.NotFound("device profile", p.ID)
	}
	r.data[p.ID] = p
	return nil
}

func (r *memProfileRepo) Delete(_ context.Context, id string) error {
	if _, ok := r.data[id]; !ok {
		return apperrors.NotFound("device profile", id)
	}
	delete(r.data, id)
	return nil
}

func (r *memProfileRepo) SeedDefaults(ctx context.Context) error {
	for _, p := range profile.DefaultProfiles() {
		p.ID = "default-" + p.Name
		p.CreatedAt = time.Now()
		p.UpdatedAt = time.Now()
		_ = r.Create(ctx, p)
	}
	return nil
}

func newTestService(t *testing.T) *profilesvc.Service {
	t.Helper()
	log := zaptest.NewLogger(t)
	repo := newMemRepo()
	return profilesvc.NewService(repo, log)
}

func TestCreateProfile_Success(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	req := &profilesvc.CreateProfileRequest{
		Name:               "Test Device",
		Manufacturer:       "Acme",
		ResolutionWidth:    1080,
		ResolutionHeight:   1920,
		Density:            420,
		RAM:                4096,
		Storage:            64,
		AndroidVersion:     "14",
		APILevel:           34,
		CPUCores:           4,
		OrientationSupport: []string{"portrait"},
	}

	p, err := svc.Create(ctx, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.ID == "" {
		t.Fatal("expected non-empty ID")
	}
	if p.Name != "Test Device" {
		t.Errorf("expected name 'Test Device', got %q", p.Name)
	}
	if p.IsDefault {
		t.Error("expected IsDefault=false for user-created profiles")
	}
}

func TestCreateProfile_ValidationFails(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.Create(ctx, &profilesvc.CreateProfileRequest{
		Name: "", // missing required field
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !apperrors.IsInvalidInput(err) {
		t.Errorf("expected CodeInvalidInput, got: %v", err)
	}
}

func TestDeleteProfile_DefaultForbidden(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_ = svc.SeedDefaults(ctx)
	profiles, _ := svc.List(ctx)

	var defaultID string
	for _, p := range profiles {
		if p.IsDefault {
			defaultID = p.ID
			break
		}
	}
	if defaultID == "" {
		t.Skip("no default profiles seeded")
	}

	err := svc.Delete(ctx, defaultID)
	if err == nil {
		t.Fatal("expected error when deleting default profile")
	}
	if !apperrors.IsConflict(err) {
		t.Errorf("expected CodeConflict, got: %v", err)
	}
}

func TestListProfiles(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_ = svc.SeedDefaults(ctx)
	profiles, err := svc.List(ctx)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(profiles) == 0 {
		t.Fatal("expected seeded profiles, got 0")
	}
}

func TestGetByID_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.GetByID(context.Background(), "nonexistent-id")
	if !apperrors.IsNotFound(err) {
		t.Errorf("expected CodeNotFound, got: %v", err)
	}
}
