# Register GoList as a Windows Scheduled Task (runs continuously at logon)
param (
    [string]$TaskName = "GoListWatcher",
    [string]$RootDir = (Resolve-Path "$PSScriptRoot\..\..")
)

$exePath = Join-Path $RootDir "golist.exe"
if (-not (Test-Path $exePath)) {
    Write-Error "golist.exe not found at $exePath. Run scripts\build.ps1 first."
    exit 1
}

$action = New-ScheduledTaskAction -Execute $exePath -Argument "process --watch" -WorkingDirectory $RootDir
$trigger = New-ScheduledTaskTrigger -AtLogOn
$settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit 0 -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)

try {
    Unregister-ScheduledTask -TaskName $TaskName -Confirm:$false -ErrorAction SilentlyContinue
    Register-ScheduledTask -TaskName $TaskName -Action $action -Trigger $trigger -Settings $settings -Description "GoList Automated eBay Ingestion Background Watcher"
    Write-Host "Scheduled task '$TaskName' registered successfully." -ForegroundColor Green
    Write-Host "Task will start at user log on. To start it right now, run: Start-ScheduledTask -TaskName '$TaskName'"
} catch {
    Write-Error "Failed to register scheduled task: $_"
}
