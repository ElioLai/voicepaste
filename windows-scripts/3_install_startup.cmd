@echo off
cd /d "%~dp0"
echo Installing VoicePaste startup command for the current Windows user...
for %%I in ("%~dp0..\VoicePaste.exe") do set "VOICEPASTE_EXE=%%~fI"
set "STARTUP_DIR=%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup"
set "STARTUP_FILE=%STARTUP_DIR%\VoicePaste.vbs"

if not exist "%VOICEPASTE_EXE%" (
  echo VoicePaste.exe not found: %VOICEPASTE_EXE%
  echo Run this script from the Windows\Diagnostics folder inside the release package.
  echo.
  pause
  exit /b 1
)

> "%STARTUP_FILE%" echo Set shell = CreateObject("WScript.Shell")
>> "%STARTUP_FILE%" echo shell.Run Chr(34) ^& "%VOICEPASTE_EXE%" ^& Chr(34), 1, False

echo Installed: %STARTUP_FILE%
echo.
pause
