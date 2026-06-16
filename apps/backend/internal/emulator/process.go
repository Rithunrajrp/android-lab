package emulator

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// avdExists returns whether the named AVD's ini file is present on disk.
func (m *manager) avdExists(name string) bool {
	avdHome := m.avdHome
	if avdHome == "" {
		home, _ := os.UserHomeDir()
		avdHome = filepath.Join(home, ".android", "avd")
	}
	_, err := os.Stat(filepath.Join(avdHome, name+".ini"))
	return err == nil
}

// processAlive returns false if the process with pid has already exited.
func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return p.Signal(syscall.Signal(0)) == nil
}

func (m *manager) StartEmulator(ctx context.Context, avdName string, opts StartOptions) (*EmulatorProcess, error) {
	if !m.avdExists(avdName) {
		avdHome := m.avdHome
		if avdHome == "" {
			home, _ := os.UserHomeDir()
			avdHome = filepath.Join(home, ".android", "avd")
		}
		return nil, fmt.Errorf("AVD %q not found in %s — create the emulator first", avdName, avdHome)
	}

	emulatorBin := m.toolPath("emulator")
	if opts.ConsolePort == 0 {
		opts.ConsolePort = 5554
	}
	if opts.GPUMode == "" {
		opts.GPUMode = "auto"
	}

	if opts.GRPCPort == 0 {
		opts.GRPCPort = opts.ConsolePort + 2000
	}

	args := []string{
		"-avd", avdName,
		"-port", fmt.Sprintf("%d", opts.ConsolePort),
		"-grpc", fmt.Sprintf("%d", opts.GRPCPort),
		"-gpu", opts.GPUMode,
	}
	if opts.NoWindow {
		args = append(args, "-no-window")
	}
	if opts.NoAudio {
		args = append(args, "-no-audio")
	}
	if opts.NoSnapshot {
		args = append(args, "-no-snapshot")
	}
	if opts.ColdBoot {
		// Cold boot: ignore the saved quickboot snapshot so hardware config
		// (e.g. camera) from config.ini and the flags below actually apply.
		args = append(args, "-no-snapshot-load")
	}
	if opts.CameraBack != "" {
		args = append(args, "-camera-back", opts.CameraBack)
	}
	if opts.CameraFront != "" {
		args = append(args, "-camera-front", opts.CameraFront)
	}

	m.log.Sugar().Infof("Starting emulator: %s %s", emulatorBin, strings.Join(args, " "))

	cmd := exec.CommandContext(ctx, emulatorBin, args...)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("starting emulator process: %w", err)
	}

	proc := &EmulatorProcess{
		PID:         cmd.Process.Pid,
		ConsolePort: opts.ConsolePort,
		ADBPort:     opts.ConsolePort + 1,
		GRPCPort:    opts.GRPCPort,
		SerialID:    fmt.Sprintf("emulator-%d", opts.ConsolePort),
	}

	// Detach the process – the goroutine below logs exit.
	go func() {
		if err := cmd.Wait(); err != nil {
			m.log.Sugar().Warnf("Emulator %s exited: %v", avdName, err)
		}
	}()

	return proc, nil
}

func (m *manager) StopEmulator(ctx context.Context, serialID string) error {
	_, err := m.adbSerial(ctx, serialID, "emu", "kill")
	if err != nil {
		// Fallback: send shell stop
		_, _ = m.adbSerial(ctx, serialID, "shell", "reboot", "-p")
	}
	return nil
}

// WaitForBoot blocks until the emulator is fully booted or the context expires.
// pid is used to detect early process death so we fail fast instead of waiting
// the full timeout.
func (m *manager) WaitForBoot(ctx context.Context, serialID string, pid int) error {
	const totalTimeout = 5 * time.Minute
	const connectTimeout = 90 * time.Second

	deadline := time.Now().Add(totalTimeout)
	timedCtx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()

	// Phase 1: wait for the device to appear as online in ADB.
	connectDeadline := time.Now().Add(connectTimeout)
	for time.Now().Before(connectDeadline) {
		select {
		case <-timedCtx.Done():
			return fmt.Errorf("emulator %s did not boot within %s", serialID, totalTimeout)
		case <-time.After(2 * time.Second):
		}

		if !processAlive(pid) {
			return fmt.Errorf("emulator process (pid %d) exited before completing boot — check AVD configuration", pid)
		}

		devices, err := m.ListDevices(timedCtx)
		if err != nil {
			continue
		}
		for _, d := range devices {
			if d.SerialID == serialID && d.State == "device" {
				goto connected
			}
		}
	}
	return fmt.Errorf("emulator %s did not appear in adb devices within %s", serialID, connectTimeout)

connected:
	// Phase 2: device is online — poll sys.boot_completed.
	for time.Now().Before(deadline) {
		select {
		case <-timedCtx.Done():
			return fmt.Errorf("emulator %s did not boot within %s", serialID, totalTimeout)
		case <-time.After(3 * time.Second):
		}

		if !processAlive(pid) {
			return fmt.Errorf("emulator process (pid %d) exited during boot", pid)
		}

		out, err := m.adbSerial(timedCtx, serialID, "shell", "getprop", "sys.boot_completed")
		if err == nil && strings.TrimSpace(out) == "1" {
			return nil
		}
	}
	return fmt.Errorf("emulator %s did not boot within %s", serialID, totalTimeout)
}

func (m *manager) IsRunning(ctx context.Context, serialID string) (bool, error) {
	devices, err := m.ListDevices(ctx)
	if err != nil {
		return false, err
	}
	for _, d := range devices {
		if d.SerialID == serialID && d.State == "device" {
			return true, nil
		}
	}
	return false, nil
}

func (m *manager) ListDevices(ctx context.Context) ([]*Device, error) {
	out, err := m.adb(ctx, "devices")
	if err != nil {
		return nil, fmt.Errorf("listing ADB devices: %w", err)
	}
	var devices []*Device
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "List of") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		devices = append(devices, &Device{
			SerialID: parts[0],
			State:    parts[1],
		})
	}
	return devices, nil
}
