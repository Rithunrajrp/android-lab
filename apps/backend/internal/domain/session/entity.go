package session

import "time"

type Status string

const (
	StatusActive   Status = "active"
	StatusStopped  Status = "stopped"
	StatusExpired  Status = "expired"
)

// Session tracks a single emulator run from start to stop.
type Session struct {
	ID          string     `json:"id"`
	EmulatorID  string     `json:"emulator_id"`
	Status      Status     `json:"status"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	StoppedAt   *time.Time `json:"stopped_at,omitempty"`
	DurationSec int        `json:"duration_seconds,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (s *Session) End(at time.Time) {
	s.StoppedAt = &at
	s.Status = StatusStopped
	if s.StartedAt != nil {
		s.DurationSec = int(at.Sub(*s.StartedAt).Seconds())
	}
}
