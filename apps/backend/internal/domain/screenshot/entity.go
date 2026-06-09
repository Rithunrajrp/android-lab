package screenshot

import "time"

type Screenshot struct {
	ID         string    `json:"id"`
	EmulatorID string    `json:"emulator_id"`
	SessionID  string    `json:"session_id,omitempty"`
	FilePath   string    `json:"file_path"`
	Filename   string    `json:"filename"`
	SizeBytes  int64     `json:"size_bytes"`
	CreatedAt  time.Time `json:"created_at"`
}
