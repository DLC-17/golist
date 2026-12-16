# Stop GoList Watcher background daemon
param (
    [string]$RootDir = (Resolve-Path "$PSScriptRoot\..\..")
)

$pidFile = Join-Path $RootDir "data\golist-watcher.pid"

$stopped = $false
if (Test-Path $pidFile) {
    $existingPid = Get-Content $pidFile -ErrorAction SilentlyContinue
    if ($existingPid) {
        $p = Get-Process -Id $existingPid -ErrorAction SilentlyContinue
        if ($p) {
            Write-Host "Stopping GoList watcher (PID $existingPid)..." -ForegroundColor Yellow
            Stop-Process -Id $existingPid -Force
            $stopped = $true
        }
    }
    Remove-Item -Path $pidFile -Force -ErrorAction SilentlyContinue
}

# Also cleanup any stray golist.exe processes
$strays = Get-Process -Name "golist" -ErrorAction SilentlyContinue
if ($strays) {
    foreach ($s in $strays) {
        Write-Host "Stopping stray GoList process (PID $($s.Id))..." -ForegroundColor Yellow
        Stop-Process -Id $s.Id -Force
        $stopped = $true
    }
}

if ($stopped) {
    Write-Host "GoList watcher stopped." -ForegroundColor Green
} else {
    Write-Host "No active GoList watcher process found." -ForegroundColor DarkGray
}
