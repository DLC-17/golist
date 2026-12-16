# Check GoList Watcher process and pipeline status
param (
    [string]$RootDir = (Resolve-Path "$PSScriptRoot\..\..")
)

$exePath = Join-Path $RootDir "golist.exe"
$pidFile = Join-Path $RootDir "data\golist-watcher.pid"
$logFile = Join-Path $RootDir "data\golist-watcher.log"
$errFile = Join-Path $RootDir "data\golist-watcher.err.log"

Write-Host "=== GoList Watcher Process Status ===" -ForegroundColor Cyan
if (Test-Path $pidFile) {
    $existingPid = Get-Content $pidFile -ErrorAction SilentlyContinue
    $p = Get-Process -Id $existingPid -ErrorAction SilentlyContinue
    if ($p) {
        Write-Host "Watcher Status: RUNNING (PID: $($p.Id), WorkingSet: $([math]::Round($p.WorkingSet64 / 1MB, 2)) MB)" -ForegroundColor Green
    } else {
        Write-Host "Watcher Status: STOPPED (stale PID file found)" -ForegroundColor Red
    }
} else {
    $p = Get-Process -Name "golist" -ErrorAction SilentlyContinue
    if ($p) {
        Write-Host "Watcher Status: RUNNING (PID: $($p.Id))" -ForegroundColor Green
    } else {
        Write-Host "Watcher Status: NOT RUNNING" -ForegroundColor DarkGray
    }
}

Write-Host "`n=== GoList Pipeline Status ===" -ForegroundColor Cyan
if (Test-Path $exePath) {
    & $exePath status
}

if ((Test-Path $errFile) -and (Get-Item $errFile).Length -gt 0) {
    Write-Host "`n=== Recent Watcher Output / Logs (Last 10 lines) ===" -ForegroundColor Cyan
    Get-Content -Path $errFile -Tail 10
} elseif (Test-Path $logFile) {
    Write-Host "`n=== Recent Watcher Output / Logs (Last 10 lines) ===" -ForegroundColor Cyan
    Get-Content -Path $logFile -Tail 10
}
