package device

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	apksvc "github.com/greenbotz/android-lab/internal/application/apk"
	emulatorsvc "github.com/greenbotz/android-lab/internal/application/emulator"
	"github.com/greenbotz/android-lab/internal/domain/device"
	domemulator "github.com/greenbotz/android-lab/internal/domain/emulator"
	"github.com/greenbotz/android-lab/internal/domain/profile"
)

var (
	errFailed  = errors.New("emulator entered failed state")
	errTimeout = errors.New("timed out waiting for emulator")
)

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// EventBus publishes domain events (implemented by the WebSocket hub).
type EventBus interface {
	Publish(event string, payload any)
}

// Tunables for the launch-and-test pipeline.
const (
	provisionTimeout = 5 * time.Minute
	bootTimeout      = 8 * time.Minute
	pipelinePollIntv = 3 * time.Second
)

// Service handles device (physical-phone replica) use cases.
type Service struct {
	repo        device.Repository
	emu         *emulatorsvc.Service
	apk         *apksvc.Service
	profileRepo profile.Repository
	events      EventBus
	log         *zap.Logger
}

func NewService(
	repo device.Repository,
	emu *emulatorsvc.Service,
	apk *apksvc.Service,
	profileRepo profile.Repository,
	events EventBus,
	log *zap.Logger,
) *Service {
	return &Service{
		repo:        repo,
		emu:         emu,
		apk:         apk,
		profileRepo: profileRepo,
		events:      events,
		log:         log.Named("device.service"),
	}
}

func (s *Service) List(ctx context.Context) ([]*device.Device, error) {
	return s.repo.List(ctx)
}

func (s *Service) GetByID(ctx context.Context, id string) (*device.Device, error) {
	return s.repo.GetByID(ctx, id)
}

// SeedDefaults ensures every curated company device exists and is linked to a
// backing emulator profile. It is additive and idempotent: new default devices
// are created, and existing ones get their backing profile backfilled if missing.
func (s *Service) SeedDefaults(ctx context.Context) error {
	existing, err := s.repo.List(ctx)
	if err != nil {
		return err
	}
	byName := make(map[string]*device.Device, len(existing))
	for _, d := range existing {
		byName[d.Name] = d
	}

	for _, def := range device.DefaultDevices() {
		profileID, err := s.ensureProfile(ctx, def)
		if err != nil {
			return err
		}
		if cur, ok := byName[def.Name]; ok {
			if cur.ProfileID == "" {
				cur.ProfileID = profileID
				if err := s.repo.Update(ctx, cur); err != nil {
					return err
				}
			}
			continue
		}
		def.ID = uuid.NewString()
		def.ProfileID = profileID
		if err := s.repo.Create(ctx, def); err != nil {
			return err
		}
	}
	return nil
}

// LaunchOptions describes a "Launch & Test" request for a device replica.
type LaunchOptions struct {
	DeviceID    string
	Name        string
	SystemImage string
	APKID       string // optional — when set, the app is installed once the emulator boots
	AutoLaunch  bool   // open the app after install
}

// Launch creates an emulator that replicates the given device. When an APK is
// supplied, it kicks off a background pipeline that boots the emulator, installs
// the app, and (optionally) launches it — a one-click "install on the device and
// test it" flow.
func (s *Service) Launch(ctx context.Context, opts LaunchOptions) (*domemulator.Emulator, error) {
	d, err := s.repo.GetByID(ctx, opts.DeviceID)
	if err != nil {
		return nil, err
	}

	// Use the device's backing profile (set at seed time); fall back to
	// ensuring one exists for devices created before profile linking.
	profileID := d.ProfileID
	if profileID == "" {
		profileID, err = s.ensureProfile(ctx, d)
		if err != nil {
			return nil, err
		}
	}

	req := &emulatorsvc.CreateEmulatorRequest{
		ProfileID:       profileID,
		Name:            opts.Name,
		SystemImage:     opts.SystemImage,
		RAMOverride:     d.RAM,
		SkinWidth:       d.ResolutionWidth,
		SkinHeight:      d.ResolutionHeight,
		DensityOverride: d.Density,
		CameraBack:      d.CameraBackMode,
		CameraFront:     d.CameraFrontMode,
	}

	emu, err := s.emu.Create(ctx, req)
	if err != nil {
		return nil, err
	}

	s.log.Info("device launched",
		zap.String("device_id", d.ID),
		zap.String("emulator_id", emu.ID),
		zap.String("profile_id", profileID),
		zap.String("apk_id", opts.APKID),
	)

	// If an APK was requested, run the boot → install → launch pipeline in the
	// background so the HTTP response stays immediate.
	if opts.APKID != "" {
		go s.runTestPipeline(context.Background(), emu.ID, opts.APKID, opts.AutoLaunch)
	}

	return emu, nil
}

// runTestPipeline drives a freshly created emulator through provisioning, boot,
// APK install, and optional app launch. Progress is reported over the event bus.
func (s *Service) runTestPipeline(ctx context.Context, emulatorID, apkID string, autoLaunch bool) {
	fail := func(stage string, err error) {
		s.log.Error("device test pipeline failed",
			zap.String("emulator_id", emulatorID), zap.String("stage", stage), zap.Error(err))
		s.events.Publish("device.test_failed", map[string]string{
			"emulator_id": emulatorID, "stage": stage, "error": errString(err),
		})
	}

	// 1. Wait for the AVD to finish provisioning (creating → stopped).
	if err := s.waitForStatus(ctx, emulatorID, provisionTimeout, func(st domemulator.Status) bool {
		return st == domemulator.StatusStopped
	}); err != nil {
		fail("provision", err)
		return
	}

	// 2. Boot the emulator.
	if _, err := s.emu.Start(ctx, emulatorID, emulatorsvc.StartEmulatorRequest{}); err != nil {
		fail("start", err)
		return
	}

	// 3. Wait for boot to complete (booting → running).
	if err := s.waitForStatus(ctx, emulatorID, bootTimeout, func(st domemulator.Status) bool {
		return st == domemulator.StatusRunning
	}); err != nil {
		fail("boot", err)
		return
	}

	s.events.Publish("device.installing", map[string]string{"emulator_id": emulatorID, "apk_id": apkID})

	// 4. Install (and optionally launch) the app.
	if err := s.apk.InstallAndLaunch(ctx, apkID, emulatorID, autoLaunch); err != nil {
		fail("install", err)
		return
	}

	s.log.Info("device test pipeline complete",
		zap.String("emulator_id", emulatorID), zap.String("apk_id", apkID))
	s.events.Publish("device.test_ready", map[string]string{"emulator_id": emulatorID, "apk_id": apkID})
}

// waitForStatus polls the emulator until done(status) is true, the emulator
// reaches a failed state, the timeout elapses, or ctx is cancelled.
func (s *Service) waitForStatus(ctx context.Context, emulatorID string, timeout time.Duration, done func(domemulator.Status) bool) error {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(pipelinePollIntv)
	defer ticker.Stop()

	for {
		e, err := s.emu.GetByID(ctx, emulatorID)
		if err != nil {
			return err
		}
		if done(e.Status) {
			return nil
		}
		if e.Status == domemulator.StatusFailed {
			return errFailed
		}
		if time.Now().After(deadline) {
			return errTimeout
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (s *Service) ensureProfile(ctx context.Context, d *device.Device) (string, error) {
	existing, err := s.profileRepo.List(ctx)
	if err != nil {
		return "", err
	}
	for _, p := range existing {
		if p.Name == d.Name {
			return p.ID, nil
		}
	}

	p := &profile.DeviceProfile{
		ID:                 uuid.NewString(),
		Name:               d.Name,
		Manufacturer:       d.Manufacturer,
		ResolutionWidth:    d.ResolutionWidth,
		ResolutionHeight:   d.ResolutionHeight,
		Density:            d.Density,
		RAM:                d.RAM,
		Storage:            d.Storage,
		AndroidVersion:     d.AndroidVersion,
		APILevel:           d.APILevel,
		CPUCores:           d.CPUCores,
		HasNotch:           d.HasNotch,
		NotchType:          d.NotchType,
		OrientationSupport: d.OrientationSupport,
		IsDefault:          false,
	}
	if err := s.profileRepo.Create(ctx, p); err != nil {
		return "", err
	}
	return p.ID, nil
}
