package emulator

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

func (m *manager) DiscoverSDK(ctx context.Context) (*SDKInfo, error) {
	sdkRoot := m.sdkRoot
	if sdkRoot == "" {
		sdkRoot = os.Getenv("ANDROID_HOME")
		if sdkRoot == "" {
			sdkRoot = os.Getenv("ANDROID_SDK_ROOT")
		}
		if sdkRoot == "" {
			home, _ := os.UserHomeDir()
			candidates := []string{
				filepath.Join(home, "Library", "Android", "sdk"),          // macOS
				filepath.Join(home, "Android", "Sdk"),                     // Linux
				filepath.Join(home, "AppData", "Local", "Android", "Sdk"), // Windows
			}
			for _, c := range candidates {
				if _, err := os.Stat(c); err == nil {
					sdkRoot = c
					break
				}
			}
		}
	}

	if sdkRoot == "" {
		return nil, fmt.Errorf("Android SDK not found: set ANDROID_HOME or ANDROID_SDK_ROOT")
	}

	info := &SDKInfo{
		SDKRoot:      sdkRoot,
		ADBPath:      filepath.Join(sdkRoot, "platform-tools", "adb"),
		EmulatorPath: filepath.Join(sdkRoot, "emulator", "emulator"),
		AVDManager:   filepath.Join(sdkRoot, "cmdline-tools", "latest", "bin", "avdmanager"),
		SDKManager:   filepath.Join(sdkRoot, "cmdline-tools", "latest", "bin", "sdkmanager"),
	}

	avdHome := m.avdHome
	if avdHome == "" {
		avdHome = os.Getenv("ANDROID_AVD_HOME")
		if avdHome == "" {
			home, _ := os.UserHomeDir()
			avdHome = filepath.Join(home, ".android", "avd")
		}
	}
	info.AVDHome = avdHome

	images, err := m.listSystemImagesFromFS(sdkRoot)
	if err == nil {
		info.SystemImages = images
	}

	m.log.Sugar().Infof("Android SDK discovered at %s", sdkRoot)
	return info, nil
}

func (m *manager) ListSystemImages(ctx context.Context) ([]SystemImage, error) {
	sdkRoot := m.sdkRoot
	if sdkRoot == "" {
		info, err := m.DiscoverSDK(ctx)
		if err != nil {
			return nil, err
		}
		sdkRoot = info.SDKRoot
	}
	return m.listSystemImagesFromFS(sdkRoot)
}

func (m *manager) listSystemImagesFromFS(sdkRoot string) ([]SystemImage, error) {
	sysImgRoot := filepath.Join(sdkRoot, "system-images")
	entries, err := os.ReadDir(sysImgRoot)
	if err != nil {
		return nil, fmt.Errorf("reading system-images: %w", err)
	}

	var images []SystemImage
	for _, apiDir := range entries {
		if !apiDir.IsDir() || !strings.HasPrefix(apiDir.Name(), "android-") {
			continue
		}
		apiStr := strings.TrimPrefix(apiDir.Name(), "android-")
		api, _ := strconv.Atoi(apiStr)

		tagEntries, _ := os.ReadDir(filepath.Join(sysImgRoot, apiDir.Name()))
		for _, tagDir := range tagEntries {
			if !tagDir.IsDir() {
				continue
			}
			abiEntries, _ := os.ReadDir(filepath.Join(sysImgRoot, apiDir.Name(), tagDir.Name()))
			for _, abiDir := range abiEntries {
				if !abiDir.IsDir() {
					continue
				}
				pkg := fmt.Sprintf("system-images;android-%s;%s;%s", apiStr, tagDir.Name(), abiDir.Name())
				images = append(images, SystemImage{
					Package:   pkg,
					APILevel:  api,
					Tag:       tagDir.Name(),
					ABI:       abiDir.Name(),
					Installed: true,
				})
			}
		}
	}
	return images, nil
}

func (m *manager) ListAVDs(ctx context.Context) ([]*AVD, error) {
	avdMgr := m.toolPath("avdmanager")
	out, err := m.run(ctx, avdMgr, "list", "avd", "-c")
	if err != nil {
		return nil, fmt.Errorf("listing AVDs: %w", err)
	}
	if out == "" {
		return nil, nil
	}

	var avds []*AVD
	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name != "" {
			avds = append(avds, &AVD{Name: name})
		}
	}
	return avds, nil
}

func (m *manager) CreateAVD(ctx context.Context, opts CreateAVDOptions) (*AVD, error) {
	avdMgr := m.toolPath("avdmanager")
	args := []string{
		"create", "avd",
		"-n", opts.Name,
		"-k", opts.SystemImage,
		"--force",
	}
	if opts.DeviceName != "" {
		args = append(args, "-d", opts.DeviceName)
	}

	m.log.Sugar().Infof("Creating AVD %q with system image %q", opts.Name, opts.SystemImage)

	// Exec avdmanager directly (not via sh -c) so semicolons in the system
	// image path are not interpreted as shell command separators.
	// avdmanager asks "Do you wish to create a custom hardware profile?" — pipe
	// "no\n" to stdin to accept defaults.
	avdCmd := exec.CommandContext(ctx, avdMgr, args...)
	avdCmd.Stdin = strings.NewReader("no\n")
	if out, err := avdCmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("creating AVD %q: %s %s: %w\noutput: %s",
			opts.Name, avdMgr, strings.Join(args, " "), err, out)
	}

	// Apply hardware config overrides
	if err := m.applyAVDConfig(opts); err != nil {
		m.log.Sugar().Warnf("Could not apply AVD hardware config: %v", err)
	}

	return &AVD{Name: opts.Name, APILevel: 0 /* parsed from image */}, nil
}

func (m *manager) applyAVDConfig(opts CreateAVDOptions) error {
	overrides := map[string]string{}
	if opts.RAMSize > 0 {
		overrides["hw.ramSize"] = strconv.Itoa(opts.RAMSize)
	}
	if opts.SkinWidth > 0 && opts.SkinHeight > 0 {
		overrides["skin.name"] = fmt.Sprintf("%dx%d", opts.SkinWidth, opts.SkinHeight)
	}
	if opts.Density > 0 {
		overrides["hw.lcd.density"] = strconv.Itoa(opts.Density)
	}
	if opts.CameraBack != "" {
		overrides["hw.camera.back"] = opts.CameraBack
	}
	if opts.CameraFront != "" {
		overrides["hw.camera.front"] = opts.CameraFront
	}

	return m.writeAVDConfig(opts.Name, overrides)
}

// avdConfigPath resolves the config.ini path for an AVD the same way
// applyAVDConfig does: m.avdHome, else ~/.android/avd/<name>.avd/config.ini.
func (m *manager) avdConfigPath(avdName string) string {
	home, _ := os.UserHomeDir()
	avdHome := m.avdHome
	if avdHome == "" {
		avdHome = filepath.Join(home, ".android", "avd")
	}
	return filepath.Join(avdHome, avdName+".avd", "config.ini")
}

// writeAVDConfig reads the AVD's config.ini, overrides existing keys (or
// appends missing ones), and writes the result back. Keys with no override
// are preserved untouched.
func (m *manager) writeAVDConfig(avdName string, overrides map[string]string) error {
	cfgPath := m.avdConfigPath(avdName)
	f, err := os.OpenFile(cfgPath, os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		applied := false
		for k, v := range overrides {
			if strings.HasPrefix(line, k+"=") {
				lines = append(lines, k+"="+v)
				delete(overrides, k)
				applied = true
				break
			}
		}
		if !applied {
			lines = append(lines, line)
		}
	}
	for k, v := range overrides {
		lines = append(lines, k+"="+v)
	}

	if err := f.Truncate(0); err != nil {
		return err
	}
	if _, err := f.Seek(0, 0); err != nil {
		return err
	}
	_, err = f.WriteString(strings.Join(lines, "\n") + "\n")
	return err
}

// SetCamera updates the AVD's config.ini camera keys (hw.camera.back /
// hw.camera.front). Takes effect on the next emulator launch.
func (m *manager) SetCamera(ctx context.Context, avdName, back, front string) error {
	overrides := map[string]string{
		"hw.camera.back":  back,
		"hw.camera.front": front,
	}
	if err := m.writeAVDConfig(avdName, overrides); err != nil {
		return fmt.Errorf("setting camera for AVD %q: %w", avdName, err)
	}
	return nil
}

// webcamLineRe matches lines like:
//
//	Camera 'webcam0' is connected to device '/dev/video0'
var webcamLineRe = regexp.MustCompile(`Camera '([^']+)'(?:\s+is connected to device '([^']*)')?`)

// ListWebcams runs `emulator -webcam-list` and parses the available host
// webcams. Never fails hard: returns an empty slice if none are found.
func (m *manager) ListWebcams(ctx context.Context) ([]Webcam, error) {
	emu := m.toolPath("emulator")
	out, err := m.run(ctx, emu, "-webcam-list")
	if err != nil {
		// Treat as "no webcams" rather than a hard failure.
		m.log.Sugar().Warnf("listing webcams: %v", err)
		return []Webcam{}, nil
	}

	webcams := []Webcam{}
	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if ms := webcamLineRe.FindStringSubmatch(line); ms != nil {
			webcams = append(webcams, Webcam{Name: ms[1], Description: ms[2]})
			continue
		}
		// Parsing uncertain: still surface one entry per non-empty line.
		webcams = append(webcams, Webcam{Name: "webcam0", Description: line})
	}
	return webcams, nil
}

func (m *manager) DeleteAVD(ctx context.Context, name string) error {
	avdMgr := m.toolPath("avdmanager")
	_, err := m.run(ctx, avdMgr, "delete", "avd", "-n", name)
	if err != nil {
		return fmt.Errorf("deleting AVD %q: %w", name, err)
	}
	return nil
}
