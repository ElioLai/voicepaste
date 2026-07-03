@echo off
cd /d "%~dp0"
for %%I in ("%~dp0..\VoicePasteReceiver.exe") do set "VOICEPASTE_EXE=%%~fI"
echo VoicePaste self-test
echo.
echo After the prompt appears, focus Notepad, Word, WeChat, a browser text box, or any target input field.
echo.
"%VOICEPASTE_EXE%" -self-test
echo.
pause
