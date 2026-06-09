package profile

import "context"

// Repository defines the persistence contract for DeviceProfiles.
// Any storage backend (SQLite, Postgres, memory) must satisfy this interface.
type Repository interface {
	Create(ctx context.Context, profile *DeviceProfile) error
	GetByID(ctx context.Context, id string) (*DeviceProfile, error)
	List(ctx context.Context) ([]*DeviceProfile, error)
	Update(ctx context.Context, profile *DeviceProfile) error
	Delete(ctx context.Context, id string) error
	SeedDefaults(ctx context.Context) error
}
