Set service = GetObject("winmgmts:\\.\root\cimv2")
count = 0

For Each name In Array("VoicePaste.exe", "VoicePasteReceiverHidden.exe")
  Set processes = service.ExecQuery("Select * from Win32_Process Where Name = '" & name & "'")
  For Each process In processes
    process.Terminate
    count = count + 1
  Next
Next

If count = 0 Then
  MsgBox "No VoicePaste process was running.", vbInformation, "VoicePaste"
Else
  MsgBox "Stopped " & count & " VoicePaste process(es).", vbInformation, "VoicePaste"
End If
