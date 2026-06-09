package recording

import "time"

type Status string

const (
	StatusRecording Status = "recording"
	StatusStopped   Status = "stopped"
	StatusFailed    Status = "failed"
)

type Recording struct {
	ID           string     `json:"id"`
	EmulatorID   string     `json:"emulator_id"`
	SessionID    string     `json:"session_id,omitempty"`
	Status       Status     `json:"status"`
	FilePath     string     `json:"file_path"`
	Filename     string     `json:"filename"`
	SizeBytes    int64      `json:"size_bytes"`
	DurationSec  int        `json:"duration_seconds"`
	RemotePath   string     `json:"-"` // path on the emulator
	StartedAt    time.Time  `json:"started_at"`
	StoppedAt    *time.Time `json:"stopped_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}
