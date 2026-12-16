# Start GoList Watcher background daemon
param (
    [string]$RootDir = (Resolve-Path "$PSScriptRoot\..\..")
)

$ErrorActionPreference = "Stop"
$exePath = Join-Path $RootDir "golist.exe"
$pidFile = Join-Path $RootDir "data\golist-watcher.pid"
$logFile = Join-Path $RootDir "data\golist-watcher.log"
$errFile = Join-Path $RootDir "data\golist-watcher.err.log"

if (-not (Test-Path $exePath)) {
    Write-Error "golist.exe not found at $exePath. Run scripts\build.ps1 first."
    exit 1
}

# Ensure data directory exists
$dataDir = Join-Path $RootDir "data"
if (-not (Test-Path $dataDir)) {
    New-Item -ItemType Directory -Path $dataDir -Force | Out-Null
}

# Check if already running
if (Test-Path $pidFile) {
    $existingPid = Get-Content $pidFile -ErrorAction SilentlyContinue
    if ($existingPid -and (Get-Process -Id $existingPid -ErrorAction SilentlyContinue)) {
        Write-Host "GoList watcher is already running (PID $existingPid)." -ForegroundColor Yellow
        exit 0
    }
}

Write-Host "Starting GoList watcher background process..." -ForegroundColor Cyan

$process = Start-Process -FilePath $exePath `
    -ArgumentList "process --watch" `
    -WorkingDirectory $RootDir `
    -RedirectStandardOutput $logFile `
    -RedirectStandardError $errFile `
    -WindowStyle Hidden `
    -PassThru

$process.Id | Out-File -FilePath $pidFile -Encoding ascii
Write-Host "GoList watcher started successfully with PID $($process.Id)" -ForegroundColor Green
Write-Host "Logging to: $logFile"
