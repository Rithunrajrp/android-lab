// Package emulator is the SDK boundary for all Android emulator operations.
// It wraps adb, avdmanager, sdkmanager, and the emulator process.
//
// Architecture note: nothing outside this package should shell out to Android
// tools directly. Future runtimes (cloud, physical devices, Appium providers)
// replace only this package without touching the application or domain layers.
package emulator

import "time"

// SDKInfo describes the Android SDK installation found on the host.
type SDKInfo struct {
	SDKRoot      string
	AVDHome      string
	ADBPath      string
	EmulatorPath string
	AVDManager   string
	SDKManager   string
	SystemImages []SystemImage
}

// SystemImage represents an installed Android system image.
type SystemImage struct {
	Package   string // e.g. "system-images;android-34;google_apis;x86_64"
	APILevel  int
	Tag       string // google_apis, google_apis_playstore, default
	ABI       string // x86_64, arm64-v8a
	Installed bool
}

// AVD is a discovered or created Android Virtual Device.
type AVD struct {
	Name       string
	DeviceName string
	APILevel   int
	ABI        string
	Skin       string
	Path       string
}

// CreateAVDOptions configures AVD creation.
type CreateAVDOptions struct {
	Name        string
	SystemImage string
	DeviceName  string // avdmanager device ID e.g. "pixel_6"
	RAMSize     int    // MB
	StorageSize int    // GB
	SkinWidth   int
	SkinHeight  int
	Density     int    // hw.lcd.density (DPI)
	CameraBack  string // hw.camera.back e.g. "virtualscene", "emulated", "none"
	CameraFront string // hw.camera.front e.g. "emulated", "webcam0", "none"
}

// StartOptions configures emulator launch.
type StartOptions struct {
	ConsolePort int
	GRPCPort    int // port for the emulator's gRPC control service
	NoWindow    bool
	NoAudio     bool
	NoSnapshot  bool
	ColdBoot    bool   // -no-snapshot-load: ignore quickboot snapshot, re-read hw config
	GPUMode     string // "auto", "host", "swiftshader_indirect"
	CameraBack  string // -camera-back  (e.g. "webcam0", "virtualscene", "emulated", "none")
	CameraFront string // -camera-front
}

// EmulatorProcess describes a running emulator.
type EmulatorProcess struct {
	PID         int
	SerialID    string // emulator-5554
	ConsolePort int
	ADBPort     int
	GRPCPort    int
}

// Device is an entry from `adb devices`.
type Device struct {
	SerialID string
	State    string // "device", "offline", "unauthorized"
}

// InputCommand represents a single device interaction.
type InputCommand struct {
	Type    InputType
	KeyCode int    // for KeyEvent
	X, Y    int    // for Tap / Swipe start
	X2, Y2  int    // for Swipe end
	Text    string // for Text
}

type InputType string

const (
	InputKeyEvent InputType = "keyevent"
	InputTap      InputType = "tap"
	InputSwipe    InputType = "swipe"
	InputText     InputType = "text"
)

// Webcam describes a host webcam available to the emulator.
type Webcam struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// LogFilter restricts logcat output.
type LogFilter struct {
	Level   string   // "V","D","I","W","E","F" or ""
	Tags    []string // empty = all tags
	PIDList []int
}

// LogLine is a parsed logcat line.
type LogLine struct {
	Level     string    `json:"level"`
	Tag       string    `json:"tag"`
	Message   string    `json:"message"`
	PID       int       `json:"pid"`
	TID       int       `json:"tid"`
	Timestamp time.Time `json:"timestamp"`
}

// DeviceMetrics is a snapshot of device resource usage.
type DeviceMetrics struct {
	CPUPercent  float64
	RAMUsedKB   int64
	RAMTotalKB  int64
	DiskUsedKB  int64
	DiskTotalKB int64
	CollectedAt time.Time
}

// Key codes for common Android key events.
const (
	KeyHome       = 3
	KeyBack       = 4
	KeyRecentApps = 187
	KeyVolumeUp   = 24
	KeyVolumeDown = 25
	KeyPower      = 26
	KeyRotateCCW  = 259
	KeyRotateCW   = 260
)
