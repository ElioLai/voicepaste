@echo off
cd /d "%~dp0"
echo Removing VoicePaste startup command for the current Windows user...
set "STARTUP_DIR=%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup"
del "%STARTUP_DIR%\VoicePaste.vbs" 2>nul
del "%STARTUP_DIR%\VoicePaste Receiver.vbs" 2>nul
del "%STARTUP_DIR%\VoicePasteReceiver.cmd" 2>nul
echo Removed startup entries if they existed.
echo.
pause
