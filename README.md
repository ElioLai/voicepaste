# VoicePaste

VoicePaste (语贴) is a lightweight LAN bridge from Android voice input to a Windows clipboard. It sends reviewed text, not audio, from an Android phone to a Windows receiver and can optionally paste it into the focused input field.

## Structure

- `android-app/`: Kotlin/Jetpack Compose Android sender.
- `windows-receiver/`: Go receiver using the Windows clipboard and keyboard APIs.
- `windows-scripts/`: local self-test, startup, and firewall helper scripts.
- `tools/`: development and protocol smoke-test helpers.

## Features

- Review-before-send text flow with send-only and send-and-clear actions.
- Optional suffix: none, space, or newline.
- Separate settings page for receiver address, port, pairing token, and auto-paste.
- LAN discovery with validation of multiple receiver candidates.
- Reachability and token checks before sending text.
- Android display name and top-bar title: `语贴`.
- Windows local self-test and dry-run protocol mode.
- Android revision `0.2.1` (`versionCode=3`) improves UDP discovery with Wi-Fi multicast handling and reports discovery errors.

## Build

Build the Android debug APK:

```bash
cd android-app
./gradlew assembleDebug
```

Build the Windows receiver from macOS or Linux with a Go toolchain:

```bash
cd windows-receiver
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o VoicePaste.exe ./cmd/voicepaste
```

Run the local protocol smoke test:

```bash
tools/smoke_test_protocol.sh
```

## Use

1. Start the Windows receiver on a trusted LAN or phone hotspot.
2. Copy its address, port, and one-time pairing token into the Android app, or use `Find`.
3. Use the Android keyboard's voice input, review the recognized text, and tap `仅发送` or `发送并清空`.
4. Enable auto-paste only when the focused Windows input field is the intended destination.

The Android app does not request microphone permission: speech recognition is provided by the active Android keyboard/input method. If discovery is blocked by a router, VPN, or firewall, enter the Windows address manually.

## Privacy and Security

VoicePaste is for trusted local networks. The receiver uses bearer-token authentication for text transfer and should not be exposed to the public Internet. This repository excludes packaged executables, APKs, ZIP files, local credentials, device data, and build output.

## License

MIT License. See `LICENSE`.
