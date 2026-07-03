#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APK="$ROOT_DIR/deliverables/VoicePaste-Android-debug.apk"

if ! command -v adb >/dev/null 2>&1; then
  echo "adb not found. Install Android platform-tools first."
  exit 1
fi

if [[ ! -f "$APK" ]]; then
  echo "APK not found: $APK"
  echo "Build it with: cd android-app && ./gradlew assembleDebug"
  exit 1
fi

DEVICE_COUNT="$(adb devices | awk 'NR > 1 && $2 == "device" { count++ } END { print count + 0 }')"
if [[ "$DEVICE_COUNT" -eq 0 ]]; then
  echo "No authorized Android device found."
  echo "Connect the phone by USB, enable USB debugging, and accept the authorization prompt."
  exit 1
fi
if [[ "$DEVICE_COUNT" -gt 1 ]]; then
  echo "Multiple Android devices found. Set ANDROID_SERIAL or disconnect extras."
  adb devices
  exit 1
fi

adb install -r "$APK"
echo "Installed: $APK"

