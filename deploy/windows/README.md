# Windows Deployment Guide for GoList

This directory provides scripts for running and managing GoList as a background service or scheduled task on Windows.

## Quick Start: Background Watcher Process

GoList includes PowerShell scripts to easily manage the watcher process in the background without needing administrator rights.

### Ingestion Folder
Drop your photo batch folders into:
- [`C:\Users\bvs\Pictures\GoList Dump`](file:///C:/Users/bvs/Pictures/GoList%20Dump) (or the junction at `data\dump`)

### 1. Start Background Watcher
```powershell
.\deploy\windows\start-watcher.ps1
```
This runs `golist.exe process --watch` in the background, writing logs to `data\golist-watcher.log`.

### 2. Check Status & Recent Logs
```powershell
.\deploy\windows\status-watcher.ps1
```

### 3. Stop Background Watcher
```powershell
.\deploy\windows\stop-watcher.ps1
```

---

## Automatic Startup: Windows Scheduled Task

To ensure the watcher starts automatically whenever you log into Windows:

### 1. Register Scheduled Task
```powershell
.\deploy\windows\register-scheduled-task.ps1
```

### 2. Manage Scheduled Task
- Start task immediately: `Start-ScheduledTask -TaskName GoListWatcher`
- Stop task: `Stop-ScheduledTask -TaskName GoListWatcher`
- View task: `Get-ScheduledTask -TaskName GoListWatcher`

### 3. Unregister Scheduled Task
```powershell
.\deploy\windows\unregister-scheduled-task.ps1
```
