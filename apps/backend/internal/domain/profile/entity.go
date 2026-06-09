package profile

import (
	"strings"
	"time"
)

// DeviceProfile is a virtual template that describes an Android device.
// It is the blueprint used when creating actual Emulators.
type DeviceProfile struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	Manufacturer       string    `json:"manufacturer"`
	ResolutionWidth    int       `json:"resolution_width"`
	ResolutionHeight   int       `json:"resolution_height"`
	Density            int       `json:"density"` // DPI
	RAM                int       `json:"ram"`     // MB
	Storage            int       `json:"storage"` // GB
	AndroidVersion     string    `json:"android_version"`
	APILevel           int       `json:"api_level"`
	CPUCores           int       `json:"cpu_cores"`
	HasNotch           bool      `json:"has_notch"`
	NotchType          string    `json:"notch_type,omitempty"`
	OrientationSupport []string  `json:"orientation_support"` // ["portrait","landscape"]
	IsDefault          bool      `json:"is_default"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (p *DeviceProfile) Validate() []string {
	var errs []string
	if strings.TrimSpace(p.Name) == "" {
		errs = append(errs, "name is required")
	}
	if strings.TrimSpace(p.Manufacturer) == "" {
		errs = append(errs, "manufacturer is required")
	}
	if p.ResolutionWidth <= 0 {
		errs = append(errs, "resolution_width must be positive")
	}
	if p.ResolutionHeight <= 0 {
		errs = append(errs, "resolution_height must be positive")
	}
	if p.Density <= 0 {
		errs = append(errs, "density must be positive")
	}
	if p.RAM <= 0 {
		errs = append(errs, "ram must be positive")
	}
	if p.Storage <= 0 {
		errs = append(errs, "storage must be positive")
	}
	if p.APILevel <= 0 {
		errs = append(errs, "api_level must be positive")
	}
	if p.CPUCores <= 0 {
		errs = append(errs, "cpu_cores must be positive")
	}
	if len(p.OrientationSupport) == 0 {
		errs = append(errs, "at least one orientation must be specified")
	}
	return errs
}

// DefaultProfiles returns the curated catalogue of pre-seeded device profiles.
func DefaultProfiles() []*DeviceProfile {
	return []*DeviceProfile{
		{
			Name: "Google Pixel 9 Pro", Manufacturer: "Google",
			ResolutionWidth: 1080, ResolutionHeight: 2400, Density: 480,
			RAM: 12288, Storage: 128, AndroidVersion: "15", APILevel: 35,
			CPUCores: 8, HasNotch: false, OrientationSupport: []string{"portrait", "landscape"},
			IsDefault: true,
		},
		{
			Name: "Google Pixel 8", Manufacturer: "Google",
			ResolutionWidth: 1080, ResolutionHeight: 2400, Density: 429,
			RAM: 8192, Storage: 128, AndroidVersion: "14", APILevel: 34,
			CPUCores: 8, HasNotch: false, OrientationSupport: []string{"portrait", "landscape"},
			IsDefault: true,
		},
		{
			Name: "Samsung Galaxy S24 Ultra", Manufacturer: "Samsung",
			ResolutionWidth: 1440, ResolutionHeight: 3088, Density: 505,
			RAM: 12288, Storage: 256, AndroidVersion: "14", APILevel: 34,
			CPUCores: 8, HasNotch: false, OrientationSupport: []string{"portrait", "landscape"},
			IsDefault: true,
		},
		{
			Name: "Samsung Galaxy S24", Manufacturer: "Samsung",
			ResolutionWidth: 1080, ResolutionHeight: 2340, Density: 416,
			RAM: 8192, Storage: 128, AndroidVersion: "14", APILevel: 34,
			CPUCores: 8, HasNotch: false, OrientationSupport: []string{"portrait", "landscape"},
			IsDefault: true,
		},
		{
			Name: "Samsung Galaxy A55", Manufacturer: "Samsung",
			ResolutionWidth: 1080, ResolutionHeight: 2340, Density: 393,
			RAM: 8192, Storage: 128, AndroidVersion: "14", APILevel: 34,
			CPUCores: 8, HasNotch: false, OrientationSupport: []string{"portrait", "landscape"},
			IsDefault: true,
		},
		{
			Name: "OnePlus 13", Manufacturer: "OnePlus",
			ResolutionWidth: 1440, ResolutionHeight: 3168, Density: 510,
			RAM: 16384, Storage: 256, AndroidVersion: "15", APILevel: 35,
			CPUCores: 8, HasNotch: false, OrientationSupport: []string{"portrait", "landscape"},
			IsDefault: true,
		},
		{
			Name: "Xiaomi 15", Manufacturer: "Xiaomi",
			ResolutionWidth: 1440, ResolutionHeight: 3200, Density: 522,
			RAM: 12288, Storage: 256, AndroidVersion: "15", APILevel: 35,
			CPUCores: 8, HasNotch: false, OrientationSupport: []string{"portrait", "landscape"},
			IsDefault: true,
		},
		{
			Name: "Redmi Note 15 Pro", Manufacturer: "Xiaomi",
			ResolutionWidth: 1220, ResolutionHeight: 2712, Density: 395,
			RAM: 8192, Storage: 128, AndroidVersion: "14", APILevel: 34,
			CPUCores: 8, HasNotch: true, NotchType: "punch-hole",
			OrientationSupport: []string{"portrait", "landscape"},
			IsDefault:          true,
		},
		{
			Name: "Nothing Phone 3", Manufacturer: "Nothing",
			ResolutionWidth: 1080, ResolutionHeight: 2412, Density: 394,
			RAM: 12288, Storage: 256, AndroidVersion: "15", APILevel: 35,
			CPUCores: 8, HasNotch: false, OrientationSupport: []string{"portrait", "landscape"},
			IsDefault: true,
		},
		{
			Name: "Oppo Find X8 Pro", Manufacturer: "Oppo",
			ResolutionWidth: 1264, ResolutionHeight: 2780, Density: 461,
			RAM: 12288, Storage: 256, AndroidVersion: "15", APILevel: 35,
			CPUCores: 8, HasNotch: false, OrientationSupport: []string{"portrait", "landscape"},
			IsDefault: true,
		},
		{
			Name: "Vivo X200 Pro", Manufacturer: "Vivo",
			ResolutionWidth: 1260, ResolutionHeight: 2800, Density: 452,
			RAM: 16384, Storage: 256, AndroidVersion: "15", APILevel: 35,
			CPUCores: 8, HasNotch: false, OrientationSupport: []string{"portrait", "landscape"},
			IsDefault: true,
		},
		{
			Name: "Realme GT 7 Pro", Manufacturer: "Realme",
			ResolutionWidth: 1264, ResolutionHeight: 2780, Density: 461,
			RAM: 12288, Storage: 256, AndroidVersion: "15", APILevel: 35,
			CPUCores: 8, HasNotch: false, OrientationSupport: []string{"portrait", "landscape"},
			IsDefault: true,
		},
	}
}
