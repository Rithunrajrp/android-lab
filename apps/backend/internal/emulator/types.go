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
	Package        string // e.g. "system-images;android-34;google_apis;x86_64"
	APILevel       int
	Tag            string // google_apis, google_apis_playstore, default
	ABI            string // x86_64, arm64-v8a
	Installed      bool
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
	Name         string
	SystemImage  string
	DeviceName   string // avdmanager device ID e.g. "pixel_6"
	RAMSize      int    // MB
	StorageSize  int    // GB
	SkinWidth    int
	SkinHeight   int
}

// StartOptions configures emulator launch.
type StartOptions struct {
	ConsolePort int
	GRPCPort    int    // port for the emulator's gRPC control service
	NoWindow    bool
	NoAudio     bool
	NoSnapshot  bool
	GPUMode     string // "auto", "host", "swiftshader_indirect"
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
	KeyHome        = 3
	KeyBack        = 4
	KeyRecentApps  = 187
	KeyVolumeUp    = 24
	KeyVolumeDown  = 25
	KeyPower       = 26
	KeyRotateCCW   = 259
	KeyRotateCW    = 260
)
