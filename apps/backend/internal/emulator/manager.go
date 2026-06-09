package emulator

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
)

// manager is the local implementation of Service.
// It delegates to ADB, AVD manager, and the emulator binary via os/exec.
type manager struct {
	sdkRoot    string
	avdHome    string
	adbPath    string
	log        *zap.Logger
	recordings map[string]*exec.Cmd // serialID -> recording proc
}

// ManagerConfig holds paths for the Android SDK toolchain.
type ManagerConfig struct {
	SDKRoot string
	AVDHome string
	ADBPath string
	Logger  *zap.Logger
}

// NewManager creates the concrete emulator service.
func NewManager(cfg ManagerConfig) Service {
	adbPath := cfg.ADBPath
	if adbPath == "" {
		adbPath = "adb"
	}
	return &manager{
		sdkRoot:    cfg.SDKRoot,
		avdHome:    cfg.AVDHome,
		adbPath:    adbPath,
		log:        cfg.Logger.Named("emulator.manager"),
		recordings: make(map[string]*exec.Cmd),
	}
}

// resolvedSDKRoot returns the Android SDK root from config, environment, or
// well-known default paths — in that priority order.
func (m *manager) resolvedSDKRoot() string {
	if m.sdkRoot != "" {
		return m.sdkRoot
	}
	if v := os.Getenv("ANDROID_HOME"); v != "" {
		return v
	}
	if v := os.Getenv("ANDROID_SDK_ROOT"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	for _, c := range []string{
		filepath.Join(home, "Library", "Android", "sdk"), // macOS
		filepath.Join(home, "Android", "Sdk"),            // Linux
		filepath.Join(home, "AppData", "Local", "Android", "Sdk"), // Windows
	} {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

func (m *manager) toolPath(tool string) string {
	sdkRoot := m.resolvedSDKRoot()
	if sdkRoot != "" {
		candidates := []string{
			filepath.Join(sdkRoot, "emulator", tool),
			filepath.Join(sdkRoot, "cmdline-tools", "latest", "bin", tool),
			filepath.Join(sdkRoot, "tools", "bin", tool),
			filepath.Join(sdkRoot, "platform-tools", tool),
		}
		for _, p := range candidates {
			if path, err := exec.LookPath(p); err == nil {
				return path
			}
		}
	}
	return tool // last resort: rely on PATH
}

func (m *manager) adb(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, m.adbPath, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("adb %s: %w\noutput: %s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out)), nil
}

func (m *manager) adbSerial(ctx context.Context, serialID string, args ...string) (string, error) {
	full := append([]string{"-s", serialID}, args...)
	return m.adb(ctx, full...)
}

func (m *manager) run(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w\noutput: %s", name, strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out)), nil
}
