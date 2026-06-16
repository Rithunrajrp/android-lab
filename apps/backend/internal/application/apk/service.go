package apk

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	domapk "github.com/greenbotz/android-lab/internal/domain/apk"
	domemulator "github.com/greenbotz/android-lab/internal/domain/emulator"
	emusvc "github.com/greenbotz/android-lab/internal/emulator"
	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

// EventBus publishes domain events.
type EventBus interface {
	Publish(event string, payload any)
}

type Service struct {
	apkRepo      domapk.Repository
	emulatorRepo domemulator.Repository
	android      emusvc.Service
	events       EventBus
	uploadDir    string
	log          *zap.Logger
}

func NewService(
	apkRepo domapk.Repository,
	emulatorRepo domemulator.Repository,
	android emusvc.Service,
	events EventBus,
	uploadDir string,
	log *zap.Logger,
) *Service {
	return &Service{
		apkRepo:      apkRepo,
		emulatorRepo: emulatorRepo,
		android:      android,
		events:       events,
		uploadDir:    uploadDir,
		log:          log.Named("apk.service"),
	}
}

// Upload stores an uploaded APK file and records its metadata.
func (s *Service) Upload(ctx context.Context, header *multipart.FileHeader, file multipart.File) (*domapk.APK, error) {
	if filepath.Ext(header.Filename) != ".apk" {
		return nil, apperrors.New(apperrors.CodeAPKInvalid, "only .apk files are accepted")
	}

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "reading upload", err)
	}

	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])

	id := uuid.NewString()
	filename := fmt.Sprintf("%s_%s", id[:8], header.Filename)
	destPath := filepath.Join(s.uploadDir, filename)

	if err := os.MkdirAll(s.uploadDir, 0755); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "creating upload directory", err)
	}

	if err := os.WriteFile(destPath, data, 0644); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInternal, "saving APK", err)
	}

	a := &domapk.APK{
		ID:        id,
		Filename:  header.Filename,
		FilePath:  destPath,
		SizeBytes: int64(len(data)),
		SHA256:    hash,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Best-effort APK metadata extraction via aapt2
	if meta, err := extractAPKMeta(destPath); err == nil {
		a.PackageName = meta.PackageName
		a.AppName = meta.AppName
		a.VersionName = meta.VersionName
		a.VersionCode = meta.VersionCode
		a.MinSDK = meta.MinSDK
		a.TargetSDK = meta.TargetSDK
	} else {
		s.log.Warn("APK metadata extraction failed", zap.String("file", header.Filename), zap.Error(err))
		a.PackageName = "unknown"
	}

	if err := s.apkRepo.Create(ctx, a); err != nil {
		return nil, err
	}

	s.log.Info("APK uploaded", zap.String("id", id), zap.String("package", a.PackageName))
	return a, nil
}

// Install installs an APK on a running emulator.
func (s *Service) Install(ctx context.Context, apkID, emulatorID string) error {
	a, err := s.apkRepo.GetByID(ctx, apkID)
	if err != nil {
		return err
	}

	e, err := s.emulatorRepo.GetByID(ctx, emulatorID)
	if err != nil {
		return err
	}
	if !e.Status.IsRunning() {
		return apperrors.New(apperrors.CodeSessionNotRunning, "emulator is not running")
	}

	if err := s.android.InstallAPK(ctx, e.SerialID, a.FilePath); err != nil {
		return apperrors.Wrap(apperrors.CodeADBError, "installing APK", err)
	}

	inst := &domapk.Installation{
		APKID:       apkID,
		EmulatorID:  emulatorID,
		InstalledAt: time.Now(),
	}
	if err := s.apkRepo.RecordInstallation(ctx, inst); err != nil {
		s.log.Warn("could not record installation", zap.Error(err))
	}

	s.events.Publish("apk.installed", map[string]string{
		"apk_id":      apkID,
		"emulator_id": emulatorID,
		"package":     a.PackageName,
	})
	return nil
}

// InstallAndLaunch installs an APK on a running emulator and, when launch is
// true, opens its default launcher activity. A launch failure is non-fatal —
// the install still counts as a success.
func (s *Service) InstallAndLaunch(ctx context.Context, apkID, emulatorID string, launch bool) error {
	if err := s.Install(ctx, apkID, emulatorID); err != nil {
		return err
	}
	if !launch {
		return nil
	}

	a, err := s.apkRepo.GetByID(ctx, apkID)
	if err != nil {
		return err
	}
	if a.PackageName == "" || a.PackageName == "unknown" {
		s.log.Warn("skipping app launch: package name unknown", zap.String("apk_id", apkID))
		return nil
	}

	e, err := s.emulatorRepo.GetByID(ctx, emulatorID)
	if err != nil {
		return err
	}
	if err := s.android.LaunchAppByPackage(ctx, e.SerialID, a.PackageName); err != nil {
		s.log.Warn("app launch after install failed", zap.String("package", a.PackageName), zap.Error(err))
		return nil
	}
	s.events.Publish("apk.launched", map[string]string{
		"apk_id":      apkID,
		"emulator_id": emulatorID,
		"package":     a.PackageName,
	})
	return nil
}

// Uninstall removes an APK from a running emulator.
func (s *Service) Uninstall(ctx context.Context, apkID, emulatorID string) error {
	a, err := s.apkRepo.GetByID(ctx, apkID)
	if err != nil {
		return err
	}
	e, err := s.emulatorRepo.GetByID(ctx, emulatorID)
	if err != nil {
		return err
	}
	if !e.Status.IsRunning() {
		return apperrors.New(apperrors.CodeSessionNotRunning, "emulator is not running")
	}

	if err := s.android.UninstallAPK(ctx, e.SerialID, a.PackageName); err != nil {
		return apperrors.Wrap(apperrors.CodeADBError, "uninstalling APK", err)
	}

	_ = s.apkRepo.MarkUninstalled(ctx, apkID, emulatorID)
	s.events.Publish("apk.uninstalled", map[string]string{
		"apk_id":      apkID,
		"emulator_id": emulatorID,
		"package":     a.PackageName,
	})
	return nil
}

func (s *Service) List(ctx context.Context) ([]*domapk.APK, error) {
	return s.apkRepo.List(ctx)
}

func (s *Service) GetByID(ctx context.Context, id string) (*domapk.APK, error) {
	return s.apkRepo.GetByID(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	a, err := s.apkRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	_ = os.Remove(a.FilePath)
	return s.apkRepo.Delete(ctx, id)
}
