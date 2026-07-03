@echo off
cd /d "%~dp0"
echo Removing Windows Firewall rule for VoicePaste Receiver...
netsh advfirewall firewall delete rule name="VoicePaste Receiver"
netsh advfirewall firewall delete rule name="VoicePaste Receiver TCP 8765"
netsh advfirewall firewall delete rule name="VoicePaste Receiver UDP 8765"
echo.
pause
