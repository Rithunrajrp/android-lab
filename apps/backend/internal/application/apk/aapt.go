package apk

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type apkMeta struct {
	PackageName string
	AppName     string
	VersionName string
	VersionCode int
	MinSDK      int
	TargetSDK   int
}

var (
	packageRe     = regexp.MustCompile(`package: name='([^']+)'`)
	versionNameRe = regexp.MustCompile(`versionName='([^']+)'`)
	versionCodeRe = regexp.MustCompile(`versionCode='(\d+)'`)
	minSDKRe      = regexp.MustCompile(`minSdkVersion:'(\d+)'`)
	targetSDKRe   = regexp.MustCompile(`targetSdkVersion:'(\d+)'`)
	appNameRe     = regexp.MustCompile(`application-label:'([^']+)'`)
)

// extractAPKMeta uses aapt (or aapt2) to parse APK metadata.
func extractAPKMeta(apkPath string) (*apkMeta, error) {
	// Try aapt2 first, then aapt
	for _, tool := range []string{"aapt2", "aapt"} {
		out, err := runAAPT(tool, apkPath)
		if err == nil {
			return parseAAPTOutput(out), nil
		}
	}
	return nil, fmt.Errorf("aapt/aapt2 not found or failed")
}

func runAAPT(tool, apkPath string) (string, error) {
	cmd := exec.Command(tool, "dump", "badging", apkPath)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func parseAAPTOutput(out string) *apkMeta {
	meta := &apkMeta{}
	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		if m := packageRe.FindStringSubmatch(line); len(m) > 1 {
			meta.PackageName = m[1]
		}
		if m := versionNameRe.FindStringSubmatch(line); len(m) > 1 {
			meta.VersionName = m[1]
		}
		if m := versionCodeRe.FindStringSubmatch(line); len(m) > 1 {
			meta.VersionCode, _ = strconv.Atoi(m[1])
		}
		if m := minSDKRe.FindStringSubmatch(line); len(m) > 1 {
			meta.MinSDK, _ = strconv.Atoi(m[1])
		}
		if m := targetSDKRe.FindStringSubmatch(line); len(m) > 1 {
			meta.TargetSDK, _ = strconv.Atoi(m[1])
		}
		if m := appNameRe.FindStringSubmatch(line); len(m) > 1 {
			meta.AppName = m[1]
		}
	}
	return meta
}
