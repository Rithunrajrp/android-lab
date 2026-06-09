package emulator

import "time"

type Status string

const (
	StatusCreating Status = "creating"
	StatusStopped  Status = "stopped"
	StatusBooting  Status = "booting"
	StatusRunning  Status = "running"
	StatusFailed   Status = "failed"
)

func (s Status) IsTerminal() bool {
	return s == StatusStopped || s == StatusFailed
}

func (s Status) IsRunning() bool {
	return s == StatusRunning
}

// Emulator represents an AVD that has been created on the host machine.
// It is the live instantiation of a DeviceProfile.
type Emulator struct {
	ID          string    `json:"id"`
	ProfileID   string    `json:"profile_id"`
	Name        string    `json:"name"`
	AVDName     string    `json:"avd_name"`
	SystemImage string    `json:"system_image,omitempty"`
	Status      Status    `json:"status"`
	SerialID    string    `json:"serial_id,omitempty"`
	ADBPort     int       `json:"adb_port,omitempty"`
	ConsolePort int       `json:"console_port,omitempty"`
	GRPCPort    int       `json:"grpc_port,omitempty"`
	ProcessID   int       `json:"process_id,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Metrics is a snapshot of an emulator's resource usage.
type Metrics struct {
	EmulatorID  string    `json:"emulator_id"`
	CPUPercent  float64   `json:"cpu_percent"`
	RAMUsedMB   int64     `json:"ram_used_mb"`
	RAMTotalMB  int64     `json:"ram_total_mb"`
	DiskUsedGB  float64   `json:"disk_used_gb"`
	DiskTotalGB float64   `json:"disk_total_gb"`
	CollectedAt time.Time `json:"collected_at"`
}
