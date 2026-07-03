# VoicePaste Real-Device Test Checklist

Use this checklist on the target Windows PC and Android phone.

## 1. Windows Local Paste

- [ ] Unzip `VoicePaste-0.2.0.zip` on Windows.
- [ ] Double-click `Windows/Diagnostics/1_self_test.cmd`.
- [ ] Focus Notepad, Word, WeChat, a browser text box, or another target input field within 5 seconds.
- [ ] Confirm `VoicePaste self-test OK` appears in the focused input field.

If this fails:

- [ ] Confirm the target input field had focus before the countdown ended.
- [ ] Try Notepad first, then test other apps.
- [ ] Check whether security software blocks simulated paste.

## 2. Windows Receiver

- [ ] Double-click `Windows/Diagnostics/2_run_receiver.cmd`.
- [ ] Confirm the console shows `Version: 0.2.0`.
- [ ] Confirm the console shows at least one `Android host` IP address.
- [ ] Copy or note the displayed token.
- [ ] If Windows Firewall prompts, allow Private network access.

## 3. Android App Setup

- [ ] Install `Android/VoicePaste-Android-debug.apk` on the phone.
- [ ] Open VoicePaste.
- [ ] Tap `Find`.
- [ ] Confirm the status includes `0.2.0`.
- [ ] Enter the Windows receiver token.
- [ ] Tap `Test`.
- [ ] Confirm the status says `Receiver 0.2.0 and token OK`.

If `Find` fails:

- [ ] Confirm the phone and PC are on the same Wi-Fi, or the PC is connected to the phone hotspot.
- [ ] Manually enter one of the `Android host` IP addresses from the Windows console.
- [ ] Run `Windows/Diagnostics/5_add_firewall_rule.cmd` as administrator, then test again.

If `Test` fails:

- [ ] Check whether the token was copied exactly.
- [ ] Run `Windows/Diagnostics/7_local_protocol_test.cmd`.
- [ ] If local protocol test passes, focus on LAN/firewall/VPN/hotspot isolation.
- [ ] If local protocol test fails, keep the Windows console output for debugging.

## 4. End-to-End Send

- [ ] Put the Windows cursor in the target input field.
- [ ] On Android, use the phone's voice input method in the VoicePaste text box.
- [ ] Review the recognized text.
- [ ] Tap `Send`.
- [ ] Confirm the text appears at the Windows cursor position.
- [ ] Test `Send and clear`.
- [ ] Test suffix options: `None`, `Space`, and `Newline`.

If sending succeeds but text appears in the wrong place:

- [ ] Re-focus the target Windows input field immediately before tapping `Send`.
- [ ] Try Notepad first to separate target-app behavior from VoicePaste behavior.

## 5. Optional Daily-Use Checks

- [ ] Run `Ready/Windows/VoicePaste.exe`.
- [ ] Minimize or close the window and confirm it stays running in the system tray.
- [ ] Click the tray icon and confirm the settings window opens again.
- [ ] Click `停止并退出` and confirm receiving stops.
- [ ] Use the `开机自启` button in `VoicePaste.exe`.
- [ ] Restart Windows or sign out/in.
- [ ] Confirm VoicePaste starts after login.
- [ ] Use the `取消自启` button if startup is not wanted.
