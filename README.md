# VoicePaste

VoicePaste, also called 语贴, is a lightweight LAN voice-paste bridge for Android and Windows.

It is useful when a Windows desktop does not have a microphone, or when you prefer using a phone-side voice input engine such as Doubao, vivo voice input, iFlytek, Gboard, or another Android keyboard. The Android app lets you review the recognized text, then sends it to the Windows receiver, which writes the text to the clipboard and can paste it into the active Windows input field.

The app does not implement speech recognition and does not send audio. It only sends reviewed text over the local network.

## Workflow

```text
Android voice input
-> review text in the Android app
-> send text to Windows over LAN
-> Windows receiver writes clipboard
-> optional Ctrl+V into the focused input box
```

## Suitable Environment

Voice input works best in a relatively private and quiet environment. A single-person room is usually better, because the phone's voice input method may hear nearby speech.

## Structure

- `android-app/`: Android sender written with Kotlin and Jetpack Compose.
- `windows-receiver/`: Windows receiver written in Go.
- `windows-scripts/`: helper scripts for Windows self-test, receiver launch, startup, firewall, and local protocol tests.
- `tools/`: local development helper scripts.
- `assets/`: icons and related assets.

## Features

- Android text input screen optimized for voice keyboard use.
- Review-before-send flow.
- Send only, or send and clear.
- Optional suffix: none, space, or newline.
- Windows receiver HTTP API protected by bearer token.
- Clipboard writing and optional Ctrl+V simulation on Windows.
- LAN receiver discovery.
- Local health and auth checks.
- Windows self-test mode.

## Build

### Windows Receiver

From `windows-receiver/`:

```bash
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o ../VoicePaste.exe ./cmd/voicepaste
```

### Android App

From `android-app/`:

```bash
./gradlew assembleDebug
```

The debug APK will be generated under:

```text
app/build/outputs/apk/debug/
```

## HTTP Endpoints

- `GET /health`: receiver reachability check.
- `GET /info`: receiver name and version check.
- `GET /auth-check`: token validation check.
- `POST /paste`: paste request.

`/auth-check` and `/paste` require:

```text
Authorization: Bearer <token>
```

## Privacy and Security

VoicePaste is intended for trusted local networks. Do not expose the receiver port to the public Internet. Use the pairing token, and only run the receiver on networks you trust.

This repository intentionally excludes packaged `.exe`, `.apk`, `.zip`, local build outputs, and personal configuration.

## License

MIT License. See `LICENSE`.
