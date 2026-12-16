# Unregister GoList Windows Scheduled Task
param (
    [string]$TaskName = "GoListWatcher"
)

try {
    Stop-ScheduledTask -TaskName $TaskName -ErrorAction SilentlyContinue
    Unregister-ScheduledTask -TaskName $TaskName -Confirm:$false
    Write-Host "Scheduled task '$TaskName' removed successfully." -ForegroundColor Green
} catch {
    Write-Host "Scheduled task '$TaskName' not found or already removed." -ForegroundColor Yellow
}
