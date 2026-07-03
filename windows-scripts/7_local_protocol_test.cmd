@echo off
cd /d "%~dp0"
echo Running VoicePaste local protocol test...
echo.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0local_protocol_test.ps1"
echo.
pause

