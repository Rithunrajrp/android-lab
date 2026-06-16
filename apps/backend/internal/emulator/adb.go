package emulator

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ─── APK Management ────────────────────────────────────────────────────────

func (m *manager) InstallAPK(ctx context.Context, serialID, apkPath string) error {
	out, err := m.adbSerial(ctx, serialID, "install", "-r", "-d", apkPath)
	if err != nil {
		return fmt.Errorf("installing APK: %w", err)
	}
	if strings.Contains(out, "FAILED") || strings.Contains(out, "Error") {
		return fmt.Errorf("APK install failed: %s", out)
	}
	return nil
}

func (m *manager) UninstallAPK(ctx context.Context, serialID, packageName string) error {
	_, err := m.adbSerial(ctx, serialID, "uninstall", packageName)
	return err
}

func (m *manager) LaunchApp(ctx context.Context, serialID, packageName, activity string) error {
	component := packageName + "/" + activity
	_, err := m.adbSerial(ctx, serialID, "shell", "am", "start", "-n", component)
	return err
}

// LaunchAppByPackage launches an app by package name only, resolving its
// default LAUNCHER activity via monkey. Use this when the main activity is
// unknown (e.g. after a fresh install).
func (m *manager) LaunchAppByPackage(ctx context.Context, serialID, packageName string) error {
	out, err := m.adbSerial(ctx, serialID, "shell", "monkey", "-p", packageName, "-c", "android.intent.category.LAUNCHER", "1")
	if err != nil {
		return fmt.Errorf("launching %s: %w", packageName, err)
	}
	if strings.Contains(out, "No activities found") || strings.Contains(out, "Error") {
		return fmt.Errorf("launching %s: %s", packageName, strings.TrimSpace(out))
	}
	return nil
}

func (m *manager) StopApp(ctx context.Context, serialID, packageName string) error {
	_, err := m.adbSerial(ctx, serialID, "shell", "am", "force-stop", packageName)
	return err
}

func (m *manager) ClearAppData(ctx context.Context, serialID, packageName string) error {
	_, err := m.adbSerial(ctx, serialID, "shell", "pm", "clear", packageName)
	return err
}

// ─── Screen ────────────────────────────────────────────────────────────────

func (m *manager) Screenshot(ctx context.Context, serialID string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, m.adbPath, "-s", serialID, "exec-out", "screencap", "-p")
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("screenshot: %w", err)
	}
	return data, nil
}

func (m *manager) StartRecording(ctx context.Context, serialID, remotePath string) error {
	if _, ok := m.recordings[serialID]; ok {
		return fmt.Errorf("recording already in progress on %s", serialID)
	}
	cmd := exec.CommandContext(ctx, m.adbPath,
		"-s", serialID, "shell", "screenrecord",
		"--verbose", remotePath,
	)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting screen recording: %w", err)
	}
	m.recordings[serialID] = cmd
	return nil
}

func (m *manager) StopRecording(ctx context.Context, serialID string) error {
	cmd, ok := m.recordings[serialID]
	if !ok {
		// Send SIGINT via ADB to the screenrecord process
		_, _ = m.adbSerial(ctx, serialID, "shell", "pkill", "-SIGINT", "screenrecord")
		return nil
	}
	if cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	delete(m.recordings, serialID)
	return nil
}

func (m *manager) PullFile(ctx context.Context, serialID, remotePath, localPath string) error {
	_, err := m.adbSerial(ctx, serialID, "pull", remotePath, localPath)
	return err
}

func (m *manager) PushFile(ctx context.Context, serialID, localPath, remotePath string) error {
	if _, err := m.adbSerial(ctx, serialID, "push", localPath, remotePath); err != nil {
		return fmt.Errorf("pushing file to %s: %w", remotePath, err)
	}
	return nil
}

// ScanMedia triggers a media scan so a pushed file appears in the device
// gallery. Best-effort: callers may ignore the returned error.
func (m *manager) ScanMedia(ctx context.Context, serialID, remotePath string) error {
	_, err := m.adbSerial(ctx, serialID, "shell", "am", "broadcast",
		"-a", "android.intent.action.MEDIA_SCANNER_SCAN_FILE",
		"-d", "file://"+remotePath)
	if err != nil {
		return fmt.Errorf("scanning media %s: %w", remotePath, err)
	}
	return nil
}

// ─── Input ─────────────────────────────────────────────────────────────────

func (m *manager) SendInput(ctx context.Context, serialID string, cmd InputCommand) error {
	switch cmd.Type {
	case InputKeyEvent:
		_, err := m.adbSerial(ctx, serialID, "shell", "input", "keyevent", strconv.Itoa(cmd.KeyCode))
		return err
	case InputTap:
		_, err := m.adbSerial(ctx, serialID, "shell", "input", "tap",
			strconv.Itoa(cmd.X), strconv.Itoa(cmd.Y))
		return err
	case InputSwipe:
		_, err := m.adbSerial(ctx, serialID, "shell", "input", "swipe",
			strconv.Itoa(cmd.X), strconv.Itoa(cmd.Y),
			strconv.Itoa(cmd.X2), strconv.Itoa(cmd.Y2))
		return err
	case InputText:
		// Escape special characters for shell
		escaped := strings.ReplaceAll(cmd.Text, " ", "%s")
		_, err := m.adbSerial(ctx, serialID, "shell", "input", "text", escaped)
		return err
	default:
		return fmt.Errorf("unknown input type: %s", cmd.Type)
	}
}

// ─── Metrics ───────────────────────────────────────────────────────────────

var memTotalRe = regexp.MustCompile(`MemTotal:\s+(\d+)\s+kB`)
var memAvailRe = regexp.MustCompile(`MemAvailable:\s+(\d+)\s+kB`)

func (m *manager) GetMetrics(ctx context.Context, serialID string) (*DeviceMetrics, error) {
	meminfo, err := m.adbSerial(ctx, serialID, "shell", "cat", "/proc/meminfo")
	if err != nil {
		return nil, fmt.Errorf("getting meminfo: %w", err)
	}

	metrics := &DeviceMetrics{CollectedAt: time.Now()}

	if ms := memTotalRe.FindStringSubmatch(meminfo); len(ms) > 1 {
		metrics.RAMTotalKB, _ = strconv.ParseInt(ms[1], 10, 64)
	}
	if ms := memAvailRe.FindStringSubmatch(meminfo); len(ms) > 1 {
		avail, _ := strconv.ParseInt(ms[1], 10, 64)
		metrics.RAMUsedKB = metrics.RAMTotalKB - avail
	}

	// Simple CPU: read /proc/stat twice
	stat1, _ := m.adbSerial(ctx, serialID, "shell", "cat", "/proc/stat")
	time.Sleep(200 * time.Millisecond)
	stat2, _ := m.adbSerial(ctx, serialID, "shell", "cat", "/proc/stat")
	metrics.CPUPercent = parseCPUPercent(stat1, stat2)

	// Disk
	df, _ := m.adbSerial(ctx, serialID, "shell", "df", "/data")
	metrics.DiskUsedKB, metrics.DiskTotalKB = parseDf(df)

	return metrics, nil
}

func parseCPUPercent(stat1, stat2 string) float64 {
	parse := func(s string) (idle, total int64) {
		line := strings.Split(s, "\n")[0]
		fields := strings.Fields(line)
		if len(fields) < 8 || fields[0] != "cpu" {
			return
		}
		vals := make([]int64, len(fields)-1)
		for i, f := range fields[1:] {
			vals[i], _ = strconv.ParseInt(f, 10, 64)
			total += vals[i]
		}
		if len(vals) > 3 {
			idle = vals[3]
		}
		return
	}
	idle1, total1 := parse(stat1)
	idle2, total2 := parse(stat2)
	dt := total2 - total1
	di := idle2 - idle1
	if dt == 0 {
		return 0
	}
	return float64(dt-di) / float64(dt) * 100
}

func parseDf(df string) (used, total int64) {
	lines := strings.Split(df, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "/data") || (len(lines) > 1 && strings.HasPrefix(line, "Filesystem")) {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 3 {
			total, _ = strconv.ParseInt(fields[1], 10, 64)
			used, _ = strconv.ParseInt(fields[2], 10, 64)
			return
		}
	}
	return
}

// ─── Logcat ────────────────────────────────────────────────────────────────

var logcatRe = regexp.MustCompile(`^(\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+)\s+(\d+)\s+(\d+)\s+([VDIWEF])\s+(\S+)\s*:\s(.*)$`)

func (m *manager) DumpLogcat(ctx context.Context, serialID string, filter LogFilter) ([]byte, error) {
	args := []string{"-s", serialID, "logcat", "-d", "-v", "threadtime"}
	if filter.Level != "" {
		args = append(args, "*:"+filter.Level)
	}
	if len(filter.Tags) > 0 {
		for _, t := range filter.Tags {
			lvl := filter.Level
			if lvl == "" {
				lvl = "V"
			}
			args = append(args, t+":"+lvl)
		}
		args = append(args, "*:S")
	}
	cmd := exec.CommandContext(ctx, m.adbPath, args...)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("adb logcat dump: %w", err)
	}
	return out, nil
}

func (m *manager) StreamLogcat(ctx context.Context, serialID string, filter LogFilter) (<-chan LogLine, <-chan error) {
	lines := make(chan LogLine, 256)
	errs := make(chan error, 1)

	go func() {
		defer close(lines)
		defer close(errs)

		args := []string{"-s", serialID, "logcat", "-v", "threadtime"}
		if filter.Level != "" {
			args = append(args, "*:"+filter.Level)
		}
		if len(filter.Tags) > 0 {
			for _, t := range filter.Tags {
				level := filter.Level
				if level == "" {
					level = "V"
				}
				args = append(args, t+":"+level)
			}
			args = append(args, "*:S") // suppress everything else
		}

		cmd := exec.CommandContext(ctx, m.adbPath, args...)
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			errs <- err
			return
		}
		if err := cmd.Start(); err != nil {
			errs <- err
			return
		}

		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				return
			default:
			}
			line := parseLogcatLine(scanner.Text())
			if line != nil {
				lines <- *line
			}
		}
		if err := scanner.Err(); err != nil && ctx.Err() == nil {
			errs <- err
		}
	}()

	return lines, errs
}

func parseLogcatLine(raw string) *LogLine {
	ms := logcatRe.FindStringSubmatch(raw)
	if ms == nil {
		return nil
	}
	ts, _ := time.Parse("01-02 15:04:05.000", ms[1])
	pid, _ := strconv.Atoi(ms[2])
	tid, _ := strconv.Atoi(ms[3])
	return &LogLine{
		Timestamp: ts,
		PID:       pid,
		TID:       tid,
		Level:     ms[4],
		Tag:       ms[5],
		Message:   ms[6],
	}
}
