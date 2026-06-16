// Package container wires all dependencies together using explicit dependency injection.
// No reflection-based DI framework is used — every dependency is an explicit constructor call.
package container

import (
	"go.uber.org/zap"

	"github.com/gin-gonic/gin"
	"github.com/greenbotz/android-lab/configs"
	apksvc "github.com/greenbotz/android-lab/internal/application/apk"
	devicesvc "github.com/greenbotz/android-lab/internal/application/device"
	emulatorsvc "github.com/greenbotz/android-lab/internal/application/emulator"
	profilesvc "github.com/greenbotz/android-lab/internal/application/profile"
	sessionsvc "github.com/greenbotz/android-lab/internal/application/session"
	"github.com/greenbotz/android-lab/internal/emulator"
	"github.com/greenbotz/android-lab/internal/infrastructure/persistence/sqlite"
	"github.com/greenbotz/android-lab/internal/interfaces/rest"
	v1 "github.com/greenbotz/android-lab/internal/interfaces/rest/v1"
	"github.com/greenbotz/android-lab/internal/interfaces/ws"
	gormdb "gorm.io/gorm"
)

// Container holds all application-level singletons.
type Container struct {
	Router          *gin.Engine
	DB              *gormdb.DB
	ProfileService  *profilesvc.Service
	DeviceService   *devicesvc.Service
	EmulatorService *emulatorsvc.Service
}

// Build constructs the dependency graph and returns a ready-to-use Container.
func Build(cfg *configs.Config, log *zap.Logger) (*Container, error) {
	// ─── Persistence ──────────────────────────────────────────────────────────
	db, err := sqlite.New(cfg.Database.Path)
	if err != nil {
		return nil, err
	}
	if err := sqlite.Migrate(db); err != nil {
		return nil, err
	}

	profileRepo := sqlite.NewProfileRepository(db)
	deviceRepo := sqlite.NewDeviceRepository(db)
	emulatorRepo := sqlite.NewEmulatorRepository(db)
	apkRepo := sqlite.NewAPKRepository(db)
	sessionRepo := sqlite.NewSessionRepository(db)
	recordingRepo := sqlite.NewRecordingRepository(db)
	screenshotRepo := sqlite.NewScreenshotRepository(db)

	// ─── Android SDK service ──────────────────────────────────────────────────
	androidSvc := emulator.NewManager(emulator.ManagerConfig{
		SDKRoot: cfg.Android.SDKRoot,
		AVDHome: cfg.Android.AVDHome,
		ADBPath: cfg.Android.ADBPath,
		Logger:  log,
	})

	// ─── WebSocket hub (EventBus) ─────────────────────────────────────────────
	hub := ws.NewHub(log)
	wsHandler := ws.NewHandler(hub, log)

	// ─── Application services ─────────────────────────────────────────────────
	profileService := profilesvc.NewService(profileRepo, log)
	emulatorService := emulatorsvc.NewService(
		emulatorRepo,
		profileRepo,
		sessionRepo,
		recordingRepo,
		screenshotRepo,
		androidSvc,
		hub,
		cfg.Android.EmulatorPort,
		cfg.Storage.ScreenshotDir,
		cfg.Storage.RecordingDir,
		log,
	)
	apkService := apksvc.NewService(
		apkRepo,
		emulatorRepo,
		androidSvc,
		hub,
		cfg.Storage.UploadsDir,
		log,
	)
	sessionService := sessionsvc.NewService(sessionRepo, log)
	deviceService := devicesvc.NewService(deviceRepo, emulatorService, apkService, profileRepo, hub, log)

	// ─── HTTP handlers ────────────────────────────────────────────────────────
	profileHandler := v1.NewProfileHandler(profileService, log)
	deviceHandler := v1.NewDeviceHandler(deviceService, log)
	emulatorHandler := v1.NewEmulatorHandler(emulatorService, log)
	apkHandler := v1.NewAPKHandler(apkService, log)
	sessionHandler := v1.NewSessionHandler(sessionService, log)
	sdkHandler := v1.NewSDKHandler(androidSvc, log)
	screenHandler := ws.NewScreenHandler(emulatorRepo, log)

	// ─── Router ───────────────────────────────────────────────────────────────
	router := rest.NewRouter(rest.RouterConfig{
		AllowedOrigins:  cfg.Server.AllowedOrigins,
		ProfileHandler:  profileHandler,
		DeviceHandler:   deviceHandler,
		EmulatorHandler: emulatorHandler,
		APKHandler:      apkHandler,
		SessionHandler:  sessionHandler,
		SDKHandler:      sdkHandler,
		WSHandler:       wsHandler,
		ScreenHandler:   screenHandler,
		WSHub:           hub,
		Log:             log,
	})

	return &Container{
		Router:          router,
		DB:              db,
		ProfileService:  profileService,
		DeviceService:   deviceService,
		EmulatorService: emulatorService,
	}, nil
}
