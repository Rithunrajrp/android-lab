#!/usr/bin/env bash
# Detects Android SDK root and prints the export lines to add to ~/.zshrc / ~/.bashrc.
# Usage:  bash scripts/setup-env.sh >> ~/.zshrc && source ~/.zshrc

set -euo pipefail

# ─── Find SDK root ────────────────────────────────────────────────────────────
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

if [[ -z "$SDK_ROOT" ]]; then
  echo "ERROR: Android SDK not found. Set ANDROID_HOME and re-run." >&2
  exit 1
fi

# ─── Find newest build-tools version ─────────────────────────────────────────
NEWEST_BUILD=$(ls -1 "$SDK_ROOT/build-tools" 2>/dev/null | sort -V | tail -1)

# ─── Emit export lines ────────────────────────────────────────────────────────
cat <<EOF

# ── Android Lab / Android SDK ────────────────────────────────────────────────
export ANDROID_HOME="$SDK_ROOT"
export ANDROID_SDK_ROOT="$SDK_ROOT"
export PATH="\$PATH:\$ANDROID_HOME/cmdline-tools/latest/bin"
export PATH="\$PATH:\$ANDROID_HOME/platform-tools"
export PATH="\$PATH:\$ANDROID_HOME/emulator"
$([ -n "$NEWEST_BUILD" ] && echo "export PATH=\"\$PATH:\$ANDROID_HOME/build-tools/$NEWEST_BUILD\"" || true)
# ─────────────────────────────────────────────────────────────────────────────
EOF
