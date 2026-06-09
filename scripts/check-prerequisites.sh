#!/usr/bin/env bash
# Checks prerequisites for Android Lab. Understands ANDROID_HOME and common macOS paths.
set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BOLD='\033[1m'
NC='\033[0m'

ok()   { echo -e "${GREEN}  ✓${NC} $1"; }
warn() { echo -e "${YELLOW}  ⚠${NC} $1"; }
fail() { echo -e "${RED}  ✗${NC} $1"; FAILED=1; }
info() { echo -e "    ${YELLOW}→${NC} $1"; }

FAILED=0
SUGGESTIONS=()

# Capture PATH before we augment it, so the "add to .zshrc" block is accurate.
ORIGINAL_PATH="$PATH"

# Augment PATH with Go's default bin directory so air/golangci-lint are found
# even when ~/go/bin isn't in the shell's persistent PATH yet.
export PATH="$HOME/go/bin:$PATH"

# ─── Resolve ANDROID_HOME ────────────────────────────────────────────────────
SDK_ROOT="${ANDROID_HOME:-}"
if [[ -z "$SDK_ROOT" ]]; then
  for candidate in \
    "$HOME/Library/Android/sdk" \
    "$HOME/Android/Sdk" \
    "/opt/android-sdk"
  do
    if [[ -d "$candidate" ]]; then
      SDK_ROOT="$candidate"
      break
    fi
  done
fi

# Augment PATH with known Android SDK tool directories so checks work even when
# the shell profile hasn't sourced them yet.
if [[ -n "$SDK_ROOT" ]]; then
  CMDLINE_BIN="$SDK_ROOT/cmdline-tools/latest/bin"
  PLATFORM_TOOLS="$SDK_ROOT/platform-tools"
  EMULATOR_BIN="$SDK_ROOT/emulator"

  export PATH="$CMDLINE_BIN:$PLATFORM_TOOLS:$EMULATOR_BIN:$PATH"

  # Also find the newest aapt2 in build-tools
  NEWEST_BUILD=$(ls -1 "$SDK_ROOT/build-tools" 2>/dev/null | sort -V | tail -1)
  if [[ -n "$NEWEST_BUILD" ]]; then
    export PATH="$SDK_ROOT/build-tools/$NEWEST_BUILD:$PATH"
  fi
fi

echo ""
echo -e "${BOLD}Android Lab — Prerequisites Check${NC}"
echo "=================================="
echo ""

# ─── Runtime: Go ─────────────────────────────────────────────────────────────
if command -v go &>/dev/null; then
  GO_VER=$(go version | awk '{print $3}' | sed 's/go//')
  ok "Go $GO_VER"
else
  fail "Go not found (required for the backend)"
  info "Install with Homebrew:  brew install go"
  info "Or download from:       https://go.dev/dl/"
  SUGGESTIONS+=("Install Go 1.24+")
fi

# ─── Runtime: Node ───────────────────────────────────────────────────────────
if command -v node &>/dev/null; then
  ok "Node $(node -v)"
else
  fail "Node.js not found"
  info "Install from: https://nodejs.org/"
fi

if command -v npm &>/dev/null; then
  ok "npm $(npm -v)"
fi

# ─── Android SDK location ────────────────────────────────────────────────────
echo ""
echo "Android SDK"
echo "-----------"

if [[ -n "$SDK_ROOT" ]]; then
  ok "SDK root: $SDK_ROOT"
else
  fail "Android SDK not found (ANDROID_HOME not set and no default location found)"
  SUGGESTIONS+=("Set ANDROID_HOME to your SDK root")
fi

# adb
if command -v adb &>/dev/null; then
  ADB_VER=$(adb version 2>&1 | head -1 | awk '{print $5}')
  ok "adb $ADB_VER"
else
  fail "adb not found"
  info "Expected: \$ANDROID_HOME/platform-tools/adb"
fi

# emulator
if command -v emulator &>/dev/null; then
  ok "emulator binary found"
else
  fail "emulator not found"
  info "Expected: \$ANDROID_HOME/emulator/emulator"
fi

# avdmanager
if command -v avdmanager &>/dev/null; then
  ok "avdmanager found"
else
  fail "avdmanager not found"
  info "Expected: \$ANDROID_HOME/cmdline-tools/latest/bin/avdmanager"
  info "Install 'Android SDK Command-line Tools (latest)' via Android Studio → SDK Manager → SDK Tools"
fi

# sdkmanager
if command -v sdkmanager &>/dev/null; then
  ok "sdkmanager found"
else
  warn "sdkmanager not found (optional)"
  info "Expected: \$ANDROID_HOME/cmdline-tools/latest/bin/sdkmanager"
fi

# aapt2
if command -v aapt2 &>/dev/null; then
  ok "aapt2 found (APK metadata extraction enabled)"
else
  warn "aapt2 not found"
  info "APK package names / versions will show as 'unknown'"
  info "Expected: \$ANDROID_HOME/build-tools/<version>/aapt2"
fi

# ─── System images ───────────────────────────────────────────────────────────
if [[ -n "$SDK_ROOT" && -d "$SDK_ROOT/system-images" ]]; then
  IMAGE_COUNT=$(find "$SDK_ROOT/system-images" -name "system.img" 2>/dev/null | wc -l | tr -d ' ')
  if [[ "$IMAGE_COUNT" -gt 0 ]]; then
    ok "$IMAGE_COUNT system image(s) installed"
    find "$SDK_ROOT/system-images" -mindepth 3 -maxdepth 3 -type d 2>/dev/null | while read -r img; do
      TAG=$(basename "$(dirname "$img")")
      ABI=$(basename "$img")
      API=$(basename "$(dirname "$(dirname "$img")")" | sed 's/android-//')
      info "  API $API · $TAG · $ABI"
    done
  else
    warn "No system images installed"
    info "Install one:  sdkmanager \"system-images;android-34;google_apis;x86_64\""
  fi
fi

# ─── Dev tools ───────────────────────────────────────────────────────────────
echo ""
echo "Development Tools"
echo "-----------------"

if command -v air &>/dev/null; then
  ok "air (hot reload)"
else
  warn "air not found — backend will run without hot reload"
  info "Install: go install github.com/air-verse/air@latest"
fi

if command -v golangci-lint &>/dev/null; then
  ok "golangci-lint"
else
  warn "golangci-lint not found (optional, for \`make lint\`)"
fi

# ─── PATH suggestions ────────────────────────────────────────────────────────
if [[ -n "$SDK_ROOT" ]]; then
  # Check whether SDK bins are actually in the persistent PATH (not just the augmented one)
  if ! echo "$ORIGINAL_PATH" | grep -q "cmdline-tools"; then
    echo ""
    echo -e "${YELLOW}PATH setup needed${NC}"
    echo "─────────────────"
    echo "Add the following to your ~/.zshrc (or ~/.bashrc):"
    echo ""
    echo -e "  ${BOLD}export ANDROID_HOME=\"$SDK_ROOT\"${NC}"
    echo -e "  ${BOLD}export PATH=\"\$PATH:\$ANDROID_HOME/cmdline-tools/latest/bin\"${NC}"
    echo -e "  ${BOLD}export PATH=\"\$PATH:\$ANDROID_HOME/platform-tools\"${NC}"
    echo -e "  ${BOLD}export PATH=\"\$PATH:\$ANDROID_HOME/emulator\"${NC}"
    if [[ -n "$NEWEST_BUILD" ]]; then
      echo -e "  ${BOLD}export PATH=\"\$PATH:\$ANDROID_HOME/build-tools/$NEWEST_BUILD\"${NC}"
    fi
    echo ""
    echo "Then run:  source ~/.zshrc"
    SUGGESTIONS+=("Add Android SDK bins to PATH in ~/.zshrc")
  fi
fi

# ─── Summary ─────────────────────────────────────────────────────────────────
echo ""

if [[ $FAILED -eq 0 ]]; then
  echo -e "${GREEN}${BOLD}All required prerequisites satisfied.${NC}"
  echo ""
  echo "Next steps:"
  echo "  make install        # Install npm + Go dependencies"
  echo "  make install-tools  # Install air + golangci-lint"
  echo "  make dev            # Start backend + frontend"
else
  echo -e "${RED}${BOLD}Some prerequisites are missing:${NC}"
  for s in "${SUGGESTIONS[@]}"; do
    echo "  • $s"
  done
  echo ""
  echo "Fix the items above, then re-run this script."
  exit 1
fi
echo ""
