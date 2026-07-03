$ErrorActionPreference = "Stop"

$Diagnostics = Split-Path -Parent $MyInvocation.MyCommand.Path
$Root = Split-Path -Parent $Diagnostics
$Receiver = Join-Path $Root "VoicePasteReceiver.exe"
$Port = 9892
$Token = "windowstest"

if (-not (Test-Path $Receiver)) {
    throw "VoicePasteReceiver.exe not found in $Root"
}

Write-Host "VoicePaste local protocol test"
Write-Host "--------------------------------"
Write-Host "Starting dry-run receiver on 127.0.0.1:$Port"

$process = Start-Process `
    -FilePath $Receiver `
    -ArgumentList "-host", "127.0.0.1", "-port", "$Port", "-token", $Token, "-dry-run=true", "-discovery=false" `
    -PassThru `
    -WindowStyle Minimized

try {
    $base = "http://127.0.0.1:$Port"
    $ready = $false
    for ($i = 0; $i -lt 30; $i++) {
        try {
            Invoke-RestMethod -Uri "$base/health" -Method Get -TimeoutSec 2 | Out-Null
            $ready = $true
            break
        } catch {
            Start-Sleep -Milliseconds 200
        }
    }
    if (-not $ready) {
        throw "Receiver did not become ready."
    }

    Invoke-RestMethod -Uri "$base/health" -Method Get -TimeoutSec 3 | Out-Null
    Write-Host "[OK] /health"

    $info = Invoke-RestMethod -Uri "$base/info" -Method Get -TimeoutSec 3
    if ($info.version -ne "0.2.0") {
        throw "Unexpected receiver version: $($info.version)"
    }
    Write-Host "[OK] /info version $($info.version)"

    Invoke-RestMethod -Uri "$base/auth-check" -Method Get -Headers @{ Authorization = "Bearer $Token" } -TimeoutSec 3 | Out-Null
    Write-Host "[OK] /auth-check with correct token"

    $wrongRejected = $false
    try {
        Invoke-RestMethod -Uri "$base/auth-check" -Method Get -Headers @{ Authorization = "Bearer wrong" } -TimeoutSec 3 | Out-Null
    } catch {
        if ($_.Exception.Response -and [int]$_.Exception.Response.StatusCode -eq 401) {
            $wrongRejected = $true
        }
    }
    if (-not $wrongRejected) {
        throw "Wrong token was not rejected with HTTP 401."
    }
    Write-Host "[OK] /auth-check rejects wrong token"

    $body = @{
        text = "windows local protocol test"
        suffix = "space"
        paste = $true
    } | ConvertTo-Json -Compress

    Invoke-RestMethod `
        -Uri "$base/paste" `
        -Method Post `
        -Headers @{ Authorization = "Bearer $Token" } `
        -ContentType "application/json; charset=utf-8" `
        -Body $body `
        -TimeoutSec 3 | Out-Null
    Write-Host "[OK] /paste dry-run"

    Write-Host ""
    Write-Host "VoicePaste local protocol test passed."
} finally {
    if ($process -and -not $process.HasExited) {
        Stop-Process -Id $process.Id -Force
    }
}
