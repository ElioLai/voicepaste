Set shell = CreateObject("WScript.Shell")
Set fso = CreateObject("Scripting.FileSystemObject")
base = fso.GetParentFolderName(WScript.ScriptFullName)
exe = fso.BuildPath(base, "VoicePaste.exe")

If Not fso.FileExists(exe) Then
  MsgBox "VoicePaste.exe not found in " & base, vbExclamation, "VoicePaste"
  WScript.Quit 1
End If

shell.Run Chr(34) & exe & Chr(34), 1, False
