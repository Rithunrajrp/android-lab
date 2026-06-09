package apk

import "time"

// APK represents an uploaded Android application package.
type APK struct {
	ID          string    `json:"id"`
	Filename    string    `json:"filename"`
	FilePath    string    `json:"file_path"`
	PackageName string    `json:"package_name"`
	AppName     string    `json:"app_name,omitempty"`
	VersionName string    `json:"version_name"`
	VersionCode int       `json:"version_code"`
	MinSDK      int       `json:"min_sdk"`
	TargetSDK   int       `json:"target_sdk"`
	SizeBytes   int64     `json:"size_bytes"`
	SHA256      string    `json:"sha256"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Installation records an APK installed on a specific emulator.
type Installation struct {
	ID          string     `json:"id"`
	APKID       string     `json:"apk_id"`
	EmulatorID  string     `json:"emulator_id"`
	InstalledAt time.Time  `json:"installed_at"`
	UninstalledAt *time.Time `json:"uninstalled_at,omitempty"`
}
