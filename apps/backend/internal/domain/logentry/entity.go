package logentry

import "time"

type Level string

const (
	LevelVerbose Level = "V"
	LevelDebug   Level = "D"
	LevelInfo    Level = "I"
	LevelWarning Level = "W"
	LevelError   Level = "E"
	LevelFatal   Level = "F"
)

// LogEntry is a single line from adb logcat.
type LogEntry struct {
	ID         string    `json:"id"`
	EmulatorID string    `json:"emulator_id"`
	SessionID  string    `json:"session_id,omitempty"`
	Level      Level     `json:"level"`
	Tag        string    `json:"tag"`
	Message    string    `json:"message"`
	PID        int       `json:"pid"`
	TID        int       `json:"tid"`
	Timestamp  time.Time `json:"timestamp"`
}
