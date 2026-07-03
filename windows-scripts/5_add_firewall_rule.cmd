@echo off
cd /d "%~dp0"
for %%I in ("%~dp0..\VoicePasteReceiver.exe") do set "VOICEPASTE_EXE=%%~fI"
echo Adding Windows Firewall Private inbound rule for VoicePasteReceiver.exe...
echo This may require running as administrator.
netsh advfirewall firewall add rule name="VoicePaste Receiver" dir=in action=allow program="%VOICEPASTE_EXE%" enable=yes profile=private
netsh advfirewall firewall add rule name="VoicePaste Receiver TCP 8765" dir=in action=allow protocol=TCP localport=8765 enable=yes profile=private
netsh advfirewall firewall add rule name="VoicePaste Receiver UDP 8765" dir=in action=allow protocol=UDP localport=8765 enable=yes profile=private
echo.
pause
