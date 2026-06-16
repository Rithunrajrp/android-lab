package sqlite

import (
	"strings"
	"time"
)

// DeviceProfileModel is the GORM storage model for profile.DeviceProfile.
type DeviceProfileModel struct {
	ID                 string `gorm:"primaryKey"`
	Name               string `gorm:"not null;uniqueIndex"`
	Manufacturer       string `gorm:"not null"`
	ResolutionWidth    int    `gorm:"not null"`
	ResolutionHeight   int    `gorm:"not null"`
	Density            int    `gorm:"not null"`
	RAM                int    `gorm:"not null"`
	Storage            int    `gorm:"not null"`
	AndroidVersion     string `gorm:"not null"`
	APILevel           int    `gorm:"not null"`
	CPUCores           int    `gorm:"not null"`
	HasNotch           bool
	NotchType          string
	OrientationSupport string // comma-separated
	IsDefault          bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (DeviceProfileModel) TableName() string { return "device_profiles" }

func (m *DeviceProfileModel) Orientations() []string {
	return strings.Split(m.OrientationSupport, ",")
}

// DeviceModel is the GORM storage model for device.Device — a curated replica
// of a real physical phone with rich hardware + camera metadata.
type DeviceModel struct {
	ID                  string `gorm:"primaryKey"`
	ProfileID           string `gorm:"index"`
	Name                string `gorm:"not null;uniqueIndex"`
	Manufacturer        string `gorm:"not null"`
	ModelCode           string
	ResolutionWidth     int `gorm:"not null"`
	ResolutionHeight    int `gorm:"not null"`
	Density             int
	RAM                 int `gorm:"not null"`
	Storage             int
	AndroidVersion      string
	APILevel            int `gorm:"not null"`
	CPUCores            int
	HasNotch            bool
	NotchType           string
	OrientationSupport  string // comma-separated
	Chipset             string
	GPU                 string
	BatteryMAH          int
	ChargingWatts       int
	DisplaySizeInches   float64
	DisplayType         string
	RefreshRateHz       int
	PeakBrightnessNits  int
	CameraRearMain      string
	CameraRearUltrawide string
	CameraRearMacro     string
	CameraFront         string
	VideoModes          string // comma-separated
	CameraBackMode      string
	CameraFrontMode     string
	IPRating            string
	WeightGrams         int
	ReleaseYear         int
	OneUIVersion        string
	Description         string
	IsReplica           bool
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func (DeviceModel) TableName() string { return "devices" }

// EmulatorModel is the GORM storage model for emulator.Emulator.
type EmulatorModel struct {
	ID          string `gorm:"primaryKey"`
	ProfileID   string `gorm:"not null;index"`
	Name        string `gorm:"not null"`
	AVDName     string `gorm:"not null;uniqueIndex"`
	SystemImage string
	Status      string `gorm:"not null;default:'stopped'"`
	SerialID    string
	ADBPort     int
	ConsolePort int
	GRPCPort    int
	ProcessID   int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (EmulatorModel) TableName() string { return "emulators" }

// SessionModel is the GORM storage model for session.Session.
type SessionModel struct {
	ID          string `gorm:"primaryKey"`
	EmulatorID  string `gorm:"not null;index"`
	Status      string `gorm:"not null;default:'active'"`
	StartedAt   *time.Time
	StoppedAt   *time.Time
	DurationSec int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (SessionModel) TableName() string { return "sessions" }

// APKModel is the GORM storage model for apk.APK.
type APKModel struct {
	ID          string `gorm:"primaryKey"`
	Filename    string `gorm:"not null"`
	FilePath    string `gorm:"not null"`
	PackageName string `gorm:"not null;index"`
	AppName     string
	VersionName string
	VersionCode int
	MinSDK      int
	TargetSDK   int
	SizeBytes   int64
	SHA256      string `gorm:"uniqueIndex"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (APKModel) TableName() string { return "apks" }

// InstallationModel records which APK was installed on which emulator.
type InstallationModel struct {
	ID            string `gorm:"primaryKey"`
	APKID         string `gorm:"not null;index"`
	EmulatorID    string `gorm:"not null;index"`
	InstalledAt   time.Time
	UninstalledAt *time.Time
}

func (InstallationModel) TableName() string { return "installations" }

// ScreenshotModel stores screenshot metadata.
type ScreenshotModel struct {
	ID         string `gorm:"primaryKey"`
	EmulatorID string `gorm:"not null;index"`
	SessionID  string `gorm:"index"`
	FilePath   string `gorm:"not null"`
	Filename   string `gorm:"not null"`
	SizeBytes  int64
	CreatedAt  time.Time
}

func (ScreenshotModel) TableName() string { return "screenshots" }

// RecordingModel stores screen recording metadata.
type RecordingModel struct {
	ID          string `gorm:"primaryKey"`
	EmulatorID  string `gorm:"not null;index"`
	SessionID   string `gorm:"index"`
	Status      string `gorm:"not null;default:'recording'"`
	FilePath    string
	Filename    string
	SizeBytes   int64
	DurationSec int
	RemotePath  string
	StartedAt   time.Time
	StoppedAt   *time.Time
	CreatedAt   time.Time
}

func (RecordingModel) TableName() string { return "recordings" }

// LogEntryModel stores persisted log entries.
type LogEntryModel struct {
	ID         string `gorm:"primaryKey"`
	EmulatorID string `gorm:"not null;index"`
	SessionID  string `gorm:"index"`
	Level      string `gorm:"not null"`
	Tag        string
	Message    string
	PID        int
	TID        int
	Timestamp  time.Time `gorm:"index"`
}

func (LogEntryModel) TableName() string { return "log_entries" }
