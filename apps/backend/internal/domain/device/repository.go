package device

import "context"

// Repository defines the persistence contract for Devices.
// The catalogue is curated, so only read + seed + create operations are exposed.
type Repository interface {
	Create(ctx context.Context, device *Device) error
	GetByID(ctx context.Context, id string) (*Device, error)
	List(ctx context.Context) ([]*Device, error)
	Update(ctx context.Context, device *Device) error
}
