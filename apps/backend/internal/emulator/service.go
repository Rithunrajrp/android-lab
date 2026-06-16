package emulator

import "context"

// Service is the primary interface for all Android emulator operations.
// Depend on this interface, not on concrete implementations.
//
// Future extension points:
//   - CloudService: implements Service but delegates to a remote API
//   - PhysicalDeviceService: implements Service for USB-attached devices
//   - AppiumService: wraps Appium for automation (separate AutomationProvider)
type Service interface {
	// SDK discovery
	DiscoverSDK(ctx context.Context) (*SDKInfo, error)
	ListSystemImages(ctx context.Context) ([]SystemImage, error)

	// AVD lifecycle
	ListAVDs(ctx context.Context) ([]*AVD, error)
	CreateAVD(ctx context.Context, opts CreateAVDOptions) (*AVD, error)
	DeleteAVD(ctx context.Context, name string) error

	// Emulator process
	StartEmulator(ctx context.Context, avdName string, opts StartOptions) (*EmulatorProcess, error)
	StopEmulator(ctx context.Context, serialID string) error
	WaitForBoot(ctx context.Context, serialID string, pid int) error
	IsRunning(ctx context.Context, serialID string) (bool, error)

	// ADB: device listing
	ListDevices(ctx context.Context) ([]*Device, error)

	// ADB: APK management
	InstallAPK(ctx context.Context, serialID, apkPath string) error
	UninstallAPK(ctx context.Context, serialID, packageName string) error
	LaunchApp(ctx context.Context, serialID, packageName, activity string) error
	LaunchAppByPackage(ctx context.Context, serialID, packageName string) error
	StopApp(ctx context.Context, serialID, packageName string) error
	ClearAppData(ctx context.Context, serialID, packageName string) error

	// ADB: screen
	Screenshot(ctx context.Context, serialID string) ([]byte, error)
	StartRecording(ctx context.Context, serialID, remotePath string) error
	StopRecording(ctx context.Context, serialID string) error
	PullFile(ctx context.Context, serialID, remotePath, localPath string) error
	PushFile(ctx context.Context, serialID, localPath, remotePath string) error
	ScanMedia(ctx context.Context, serialID, remotePath string) error

	// Camera
	SetCamera(ctx context.Context, avdName, back, front string) error
	ListWebcams(ctx context.Context) ([]Webcam, error)

	// ADB: input
	SendInput(ctx context.Context, serialID string, cmd InputCommand) error

	// ADB: metrics
	GetMetrics(ctx context.Context, serialID string) (*DeviceMetrics, error)

	// ADB: logs
	StreamLogcat(ctx context.Context, serialID string, filter LogFilter) (<-chan LogLine, <-chan error)
	DumpLogcat(ctx context.Context, serialID string, filter LogFilter) ([]byte, error)
}

// AutomationProvider is reserved for Phase 6 Appium/UIAutomator integration.
// Not implemented; declared here to anchor the extension point in the type system.
type AutomationProvider interface {
	StartSession(ctx context.Context, capabilities map[string]any) (string, error)
	EndSession(ctx context.Context, sessionID string) error
}

// DeviceProvider abstracts the source of devices (local, cloud, physical).
// Implemented by this package for local; replaceable for distributed lab.
type DeviceProvider interface {
	ListDevices(ctx context.Context) ([]*Device, error)
	GetDevice(ctx context.Context, serialID string) (*Device, error)
}

// RecordingProvider abstracts screen recording backends.
type RecordingProvider interface {
	Start(ctx context.Context, serialID, remotePath string) error
	Stop(ctx context.Context, serialID string) error
	Download(ctx context.Context, serialID, remotePath, localPath string) error
}

// StreamingProvider abstracts screen-streaming backends (mjpeg, websocket-video).
// Reserved for Phase 5 real-time interaction.
type StreamingProvider interface {
	StartStream(ctx context.Context, serialID string) (string, error) // returns stream URL
	StopStream(ctx context.Context, serialID string) error
}
