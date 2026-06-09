package apk

import "context"

type Repository interface {
	Create(ctx context.Context, apk *APK) error
	GetByID(ctx context.Context, id string) (*APK, error)
	GetByPackageName(ctx context.Context, packageName string) (*APK, error)
	List(ctx context.Context) ([]*APK, error)
	Delete(ctx context.Context, id string) error

	RecordInstallation(ctx context.Context, inst *Installation) error
	GetInstallations(ctx context.Context, emulatorID string) ([]*Installation, error)
	MarkUninstalled(ctx context.Context, apkID, emulatorID string) error
}
