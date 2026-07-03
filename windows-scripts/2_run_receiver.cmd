@echo off
cd /d "%~dp0"
for %%I in ("%~dp0..\VoicePasteReceiver.exe") do set "VOICEPASTE_EXE=%%~fI"
echo VoicePaste receiver
echo.
echo Keep this window open while using Android Send.
echo Allow Private network access if Windows Firewall asks.
echo.
"%VOICEPASTE_EXE%"
echo.
pause
