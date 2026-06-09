package emulator

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	domemulator "github.com/greenbotz/android-lab/internal/domain/emulator"
	"github.com/greenbotz/android-lab/internal/domain/profile"
	"github.com/greenbotz/android-lab/internal/domain/recording"
	"github.com/greenbotz/android-lab/internal/domain/screenshot"
	"github.com/greenbotz/android-lab/internal/domain/session"
	emusvc "github.com/greenbotz/android-lab/internal/emulator"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

var avdNameRe = regexp.MustCompile(`[^a-zA-Z0-9_\-]`)

// CreateEmulatorRequest carries parameters for creating a new emulator from a profile.
type CreateEmulatorRequest struct {
	ProfileID   string `json:"profile_id"`
	Name        string `json:"name"`
	SystemImage string `json:"system_image"` // e.g. "system-images;android-34;google_apis;x86_64"
}

// StartEmulatorRequest carries runtime options for launching an emulator.
type StartEmulatorRequest struct {
	NoWindow bool `json:"no_window"`
}

// EventBus publishes domain events (implemented by the WebSocket hub).
type EventBus interface {
	Publish(event string, payload any)
}

// Service handles emulator lifecycle use cases.
type Service struct {
	emulatorRepo   domemulator.Repository
	profileRepo    profile.Repository
	sessionRepo    session.Repository
	recordingRepo  recording.Repository
	screenshotRepo screenshot.Repository
	android        emusvc.Service
	events         EventBus
	basePort       int
	screenshotDir  string
	recordingDir   string
	log            *zap.Logger
}

func NewService(
	emulatorRepo domemulator.Repository,
	profileRepo profile.Repository,
	sessionRepo session.Repository,
	recordingRepo recording.Repository,
	screenshotRepo screenshot.Repository,
	android emusvc.Service,
	events EventBus,
	basePort int,
	screenshotDir string,
	recordingDir string,
	log *zap.Logger,
) *Service {
	return &Service{
		emulatorRepo:   emulatorRepo,
		profileRepo:    profileRepo,
		sessionRepo:    sessionRepo,
		recordingRepo:  recordingRepo,
		screenshotRepo: screenshotRepo,
		android:        android,
		events:         events,
		basePort:       basePort,
		screenshotDir:  screenshotDir,
		recordingDir:   recordingDir,
		log:            log.Named("emulator.service"),
	}
}

func (s *Service) Create(ctx context.Context, req *CreateEmulatorRequest) (*domemulator.Emulator, error) {
	if _, err := s.profileRepo.GetByID(ctx, req.ProfileID); err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, apperrors.InvalidInput("name", "name is required")
	}

	avdName := avdNameRe.ReplaceAllString(name, "_")

	e := &domemulator.Emulator{
		ID:          uuid.NewString(),
		ProfileID:   req.ProfileID,
		Name:        name,
		AVDName:     avdName,
		SystemImage: req.SystemImage,
		Status:      domemulator.StatusCreating,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.emulatorRepo.Create(ctx, e); err != nil {
		return nil, err
	}

	// Create the AVD in a background goroutine so the HTTP response is immediate.
	go s.provisionAVD(context.Background(), e, req.SystemImage)

	return e, nil
}

func (s *Service) provisionAVD(ctx context.Context, e *domemulator.Emulator, systemImage string) {
	opts := emusvc.CreateAVDOptions{
		Name:        e.AVDName,
		SystemImage: systemImage,
	}
	if _, err := s.android.CreateAVD(ctx, opts); err != nil {
		s.log.Error("AVD creation failed", zap.String("emulator", e.ID), zap.Error(err))
		_ = s.emulatorRepo.UpdateStatus(ctx, e.ID, domemulator.StatusFailed)
		s.events.Publish("emulator.failed", map[string]string{"emulator_id": e.ID, "error": err.Error()})
		return
	}
	_ = s.emulatorRepo.UpdateStatus(ctx, e.ID, domemulator.StatusStopped)
	s.events.Publish("emulator.created", map[string]string{"emulator_id": e.ID})
}

func (s *Service) List(ctx context.Context) ([]*domemulator.Emulator, error) {
	return s.emulatorRepo.List(ctx)
}

func (s *Service) GetByID(ctx context.Context, id string) (*domemulator.Emulator, error) {
	return s.emulatorRepo.GetByID(ctx, id)
}

func (s *Service) Start(ctx context.Context, id string, req StartEmulatorRequest) (*domemulator.Emulator, error) {
	e, err := s.emulatorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if e.Status == domemulator.StatusRunning || e.Status == domemulator.StatusBooting {
		return e, nil // idempotent
	}

	port, err := s.nextAvailablePort(ctx)
	if err != nil {
		return nil, err
	}

	_ = s.emulatorRepo.UpdateStatus(ctx, id, domemulator.StatusBooting)
	s.events.Publish("emulator.booting", map[string]string{"emulator_id": id})

	go s.bootEmulator(context.Background(), e, port, req)
	return e, nil
}

func (s *Service) bootEmulator(ctx context.Context, e *domemulator.Emulator, port int, req StartEmulatorRequest) {
	startOpts := emusvc.StartOptions{
		ConsolePort: port,
		NoWindow:    req.NoWindow,
		NoAudio:     true,
	}

	proc, err := s.android.StartEmulator(ctx, e.AVDName, startOpts)
	if err != nil && strings.Contains(err.Error(), "not found") && e.SystemImage != "" {
		s.log.Info("AVD missing, auto-recreating",
			zap.String("emulator", e.ID),
			zap.String("avd", e.AVDName),
			zap.String("system_image", e.SystemImage),
		)
		if _, createErr := s.android.CreateAVD(ctx, emusvc.CreateAVDOptions{
			Name:        e.AVDName,
			SystemImage: e.SystemImage,
		}); createErr != nil {
			s.log.Error("auto-recreate AVD failed", zap.String("emulator", e.ID), zap.Error(createErr))
		} else {
			proc, err = s.android.StartEmulator(ctx, e.AVDName, startOpts)
		}
	}
	if err != nil {
		s.log.Error("emulator start failed", zap.String("emulator", e.ID), zap.Error(err))
		_ = s.emulatorRepo.UpdateStatus(ctx, e.ID, domemulator.StatusFailed)
		s.events.Publish("emulator.failed", map[string]string{"emulator_id": e.ID, "error": err.Error()})
		return
	}

	e.SerialID = proc.SerialID
	e.ConsolePort = proc.ConsolePort
	e.ADBPort = proc.ADBPort
	e.GRPCPort = proc.GRPCPort
	e.ProcessID = proc.PID
	e.Status = domemulator.StatusBooting
	_ = s.emulatorRepo.Update(ctx, e)

	if err := s.android.WaitForBoot(ctx, proc.SerialID, proc.PID); err != nil {
		s.log.Error("emulator boot timeout", zap.String("emulator", e.ID), zap.Error(err))
		_ = s.emulatorRepo.UpdateStatus(ctx, e.ID, domemulator.StatusFailed)
		s.events.Publish("emulator.failed", map[string]string{"emulator_id": e.ID, "error": err.Error()})
		return
	}

	_ = s.emulatorRepo.UpdateStatus(ctx, e.ID, domemulator.StatusRunning)
	s.events.Publish("emulator.started", map[string]string{"emulator_id": e.ID, "serial_id": proc.SerialID})

	// Create a session record.
	now := time.Now()
	sess := &session.Session{
		ID:         uuid.NewString(),
		EmulatorID: e.ID,
		Status:     session.StatusActive,
		StartedAt:  &now,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	_ = s.sessionRepo.Create(ctx, sess)
}

func (s *Service) Stop(ctx context.Context, id string) error {
	e, err := s.emulatorRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if e.Status.IsTerminal() {
		return nil
	}

	if e.SerialID != "" {
		if err := s.android.StopEmulator(ctx, e.SerialID); err != nil {
			s.log.Warn("graceful stop failed, updating status anyway", zap.Error(err))
		}
	}

	_ = s.emulatorRepo.UpdateStatus(ctx, id, domemulator.StatusStopped)

	// Close active session
	if sess, err := s.sessionRepo.GetActiveByEmulator(ctx, id); err == nil {
		sess.End(time.Now())
		_ = s.sessionRepo.Update(ctx, sess)
	}

	s.events.Publish("emulator.stopped", map[string]string{"emulator_id": id})
	return nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	e, err := s.emulatorRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if !e.Status.IsTerminal() {
		return apperrors.New(apperrors.CodeConflict, "stop the emulator before deleting it")
	}

	if err := s.android.DeleteAVD(ctx, e.AVDName); err != nil {
		s.log.Warn("AVD deletion failed", zap.String("avd", e.AVDName), zap.Error(err))
	}

	return s.emulatorRepo.Delete(ctx, id)
}

func (s *Service) GetMetrics(ctx context.Context, id string) (*domemulator.Metrics, error) {
	e, err := s.emulatorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !e.Status.IsRunning() {
		return nil, apperrors.New(apperrors.CodeSessionNotRunning, "emulator is not running")
	}

	raw, err := s.android.GetMetrics(ctx, e.SerialID)
	if err != nil {
		return nil, err
	}

	return &domemulator.Metrics{
		EmulatorID:  id,
		CPUPercent:  raw.CPUPercent,
		RAMUsedMB:   raw.RAMUsedKB / 1024,
		RAMTotalMB:  raw.RAMTotalKB / 1024,
		DiskUsedGB:  float64(raw.DiskUsedKB) / 1024 / 1024,
		DiskTotalGB: float64(raw.DiskTotalKB) / 1024 / 1024,
		CollectedAt: raw.CollectedAt,
	}, nil
}

func (s *Service) Screenshot(ctx context.Context, id string) ([]byte, error) {
	e, err := s.emulatorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !e.Status.IsRunning() {
		return nil, apperrors.New(apperrors.CodeSessionNotRunning, "emulator is not running")
	}
	return s.android.Screenshot(ctx, e.SerialID)
}

func (s *Service) SendInput(ctx context.Context, id string, cmd emusvc.InputCommand) error {
	e, err := s.emulatorRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if !e.Status.IsRunning() {
		return apperrors.New(apperrors.CodeSessionNotRunning, "emulator is not running")
	}
	return s.android.SendInput(ctx, e.SerialID, cmd)
}

// StreamLogcat starts a logcat stream for the emulator with the given ID.
// The returned channels are closed when ctx is cancelled or the emulator stops.
func (s *Service) StreamLogcat(ctx context.Context, id string, filter emusvc.LogFilter) (<-chan emusvc.LogLine, <-chan error, error) {
	e, err := s.emulatorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if !e.Status.IsRunning() {
		return nil, nil, apperrors.New(apperrors.CodeSessionNotRunning, "emulator is not running")
	}
	lines, errs := s.android.StreamLogcat(ctx, e.SerialID, filter)
	return lines, errs, nil
}

// StartMetricsPoller pushes emulator.metrics WS events every 5 s for all
// running emulators. Call once after startup; it exits when ctx is cancelled.
func (s *Service) StartMetricsPoller(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				s.pushMetrics(ctx)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (s *Service) pushMetrics(ctx context.Context) {
	running, err := s.emulatorRepo.ListByStatus(ctx, domemulator.StatusRunning)
	if err != nil || len(running) == 0 {
		return
	}
	for _, e := range running {
		m, err := s.android.GetMetrics(ctx, e.SerialID)
		if err != nil {
			s.log.Debug("metrics poll failed", zap.String("emulator", e.ID), zap.Error(err))
			continue
		}
		s.events.Publish("emulator.metrics", &domemulator.Metrics{
			EmulatorID:  e.ID,
			CPUPercent:  m.CPUPercent,
			RAMUsedMB:   m.RAMUsedKB / 1024,
			RAMTotalMB:  m.RAMTotalKB / 1024,
			DiskUsedGB:  float64(m.DiskUsedKB) / 1024 / 1024,
			DiskTotalGB: float64(m.DiskTotalKB) / 1024 / 1024,
			CollectedAt: m.CollectedAt,
		})
	}
}

// Reconcile marks running/booting emulators as stopped when they are no longer
// visible to adb. Call once at startup to recover from server crashes or restarts.
func (s *Service) Reconcile(ctx context.Context) {
	running, _ := s.emulatorRepo.ListByStatus(ctx, domemulator.StatusRunning)
	booting, _ := s.emulatorRepo.ListByStatus(ctx, domemulator.StatusBooting)
	candidates := append(running, booting...)
	if len(candidates) == 0 {
		return
	}

	activeSerials := map[string]bool{}
	if devices, err := s.android.ListDevices(ctx); err == nil {
		for _, d := range devices {
			if d.State == "device" {
				activeSerials[d.SerialID] = true
			}
		}
	}

	for _, e := range candidates {
		if e.SerialID != "" && activeSerials[e.SerialID] {
			continue
		}
		s.log.Info("reconcile: orphaned emulator marked stopped",
			zap.String("id", e.ID), zap.String("serial", e.SerialID))
		_ = s.emulatorRepo.UpdateStatus(ctx, e.ID, domemulator.StatusStopped)
		if sess, err := s.sessionRepo.GetActiveByEmulator(ctx, e.ID); err == nil {
			sess.End(time.Now())
			_ = s.sessionRepo.Update(ctx, sess)
		}
	}
}

func (s *Service) nextAvailablePort(ctx context.Context) (int, error) {
	running, err := s.emulatorRepo.ListByStatus(ctx, domemulator.StatusRunning)
	if err != nil {
		return 0, err
	}
	booting, err := s.emulatorRepo.ListByStatus(ctx, domemulator.StatusBooting)
	if err != nil {
		return 0, err
	}
	used := make(map[int]bool)
	for _, e := range append(running, booting...) {
		if e.ConsolePort > 0 {
			used[e.ConsolePort] = true
		}
	}
	for port := s.basePort; port <= s.basePort+20; port += 2 {
		if !used[port] {
			return port, nil
		}
	}
	return 0, fmt.Errorf("no available emulator ports in range %d-%d", s.basePort, s.basePort+20)
}

// ─── Phase 4: Screenshots ─────────────────────────────────────────────────────

func (s *Service) CaptureScreenshot(ctx context.Context, id string) (*screenshot.Screenshot, error) {
	e, err := s.emulatorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !e.Status.IsRunning() {
		return nil, apperrors.New(apperrors.CodeSessionNotRunning, "emulator is not running")
	}

	data, err := s.android.Screenshot(ctx, e.SerialID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeADBError, "screenshot failed", err)
	}

	if err := os.MkdirAll(s.screenshotDir, 0755); err != nil {
		return nil, apperrors.Internal(err)
	}

	filename := fmt.Sprintf("%s_%d.png", e.AVDName, time.Now().UnixMilli())
	filePath := filepath.Join(s.screenshotDir, filename)
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return nil, apperrors.Internal(err)
	}

	ss := &screenshot.Screenshot{
		ID:         uuid.NewString(),
		EmulatorID: id,
		FilePath:   filePath,
		Filename:   filename,
		SizeBytes:  int64(len(data)),
		CreatedAt:  time.Now(),
	}
	if err := s.screenshotRepo.Create(ctx, ss); err != nil {
		return nil, apperrors.Internal(err)
	}
	s.events.Publish("screenshot.captured", map[string]string{"emulator_id": id, "screenshot_id": ss.ID})
	return ss, nil
}

func (s *Service) ListScreenshots(ctx context.Context, id string) ([]*screenshot.Screenshot, error) {
	return s.screenshotRepo.ListByEmulator(ctx, id)
}

func (s *Service) GetScreenshot(ctx context.Context, id, ssID string) (*screenshot.Screenshot, error) {
	ss, err := s.screenshotRepo.GetByID(ctx, ssID)
	if err != nil {
		return nil, err
	}
	if ss.EmulatorID != id {
		return nil, apperrors.NotFound("screenshot", ssID)
	}
	return ss, nil
}

func (s *Service) DeleteScreenshot(ctx context.Context, id, ssID string) error {
	ss, err := s.GetScreenshot(ctx, id, ssID)
	if err != nil {
		return err
	}
	_ = os.Remove(ss.FilePath)
	return s.screenshotRepo.Delete(ctx, ssID)
}

// ─── Phase 4: Recordings ──────────────────────────────────────────────────────

func (s *Service) StartRecording(ctx context.Context, id string) (*recording.Recording, error) {
	e, err := s.emulatorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !e.Status.IsRunning() {
		return nil, apperrors.New(apperrors.CodeSessionNotRunning, "emulator is not running")
	}

	// Only one active recording per emulator
	if _, err := s.recordingRepo.GetActiveByEmulator(ctx, id); err == nil {
		return nil, apperrors.AlreadyExists("recording", "active recording already in progress")
	}

	recID := uuid.NewString()
	remotePath := fmt.Sprintf("/sdcard/recording_%s.mp4", recID)

	if err := s.android.StartRecording(ctx, e.SerialID, remotePath); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeADBError, "start recording failed", err)
	}

	now := time.Now()
	rec := &recording.Recording{
		ID:         recID,
		EmulatorID: id,
		Status:     recording.StatusRecording,
		RemotePath: remotePath,
		StartedAt:  now,
		CreatedAt:  now,
	}
	if err := s.recordingRepo.Create(ctx, rec); err != nil {
		_ = s.android.StopRecording(context.Background(), e.SerialID)
		return nil, apperrors.Internal(err)
	}

	s.events.Publish("recording.started", map[string]string{"emulator_id": id, "recording_id": rec.ID})
	return rec, nil
}

func (s *Service) StopRecording(ctx context.Context, id string) (*recording.Recording, error) {
	e, err := s.emulatorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	rec, err := s.recordingRepo.GetActiveByEmulator(ctx, id)
	if err != nil {
		return nil, apperrors.New(apperrors.CodeNotFound, "no active recording for this emulator")
	}

	if err := s.android.StopRecording(ctx, e.SerialID); err != nil {
		s.log.Warn("stop recording failed", zap.Error(err))
	}

	// Give screenrecord a moment to flush and finalize the MP4
	time.Sleep(500 * time.Millisecond)

	if err := os.MkdirAll(s.recordingDir, 0755); err != nil {
		return nil, apperrors.Internal(err)
	}

	filename := fmt.Sprintf("%s_%d.mp4", e.AVDName, rec.StartedAt.UnixMilli())
	localPath := filepath.Join(s.recordingDir, filename)

	if err := s.android.PullFile(ctx, e.SerialID, rec.RemotePath, localPath); err != nil {
		s.log.Warn("pull recording failed", zap.Error(err))
		rec.Status = recording.StatusFailed
	} else {
		info, _ := os.Stat(localPath)
		now := time.Now()
		rec.Status = recording.StatusStopped
		rec.FilePath = localPath
		rec.Filename = filename
		rec.StoppedAt = &now
		rec.DurationSec = int(now.Sub(rec.StartedAt).Seconds())
		if info != nil {
			rec.SizeBytes = info.Size()
		}
	}

	_ = s.recordingRepo.Update(ctx, rec)
	s.events.Publish("recording.stopped", map[string]string{"emulator_id": id, "recording_id": rec.ID})
	return rec, nil
}

func (s *Service) ListRecordings(ctx context.Context, id string) ([]*recording.Recording, error) {
	return s.recordingRepo.ListByEmulator(ctx, id)
}

func (s *Service) GetRecording(ctx context.Context, id, recID string) (*recording.Recording, error) {
	rec, err := s.recordingRepo.GetByID(ctx, recID)
	if err != nil {
		return nil, err
	}
	if rec.EmulatorID != id {
		return nil, apperrors.NotFound("recording", recID)
	}
	return rec, nil
}

func (s *Service) DeleteRecording(ctx context.Context, id, recID string) error {
	rec, err := s.GetRecording(ctx, id, recID)
	if err != nil {
		return err
	}
	_ = os.Remove(rec.FilePath)
	return s.recordingRepo.Delete(ctx, recID)
}

// ─── Phase 4: Logcat Export ───────────────────────────────────────────────────

func (s *Service) ExportLogcat(ctx context.Context, id string) ([]byte, error) {
	e, err := s.emulatorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !e.Status.IsRunning() {
		return nil, apperrors.New(apperrors.CodeSessionNotRunning, "emulator is not running")
	}
	return s.android.DumpLogcat(ctx, e.SerialID, emusvc.LogFilter{})
}
