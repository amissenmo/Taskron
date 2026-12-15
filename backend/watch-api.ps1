# Keep the CRM API alive.
#
# The API kept dying silently: it was started as a child of the agent's shell, and
# when that shell exited the process was taken down with it. The Angular dev server
# kept running, so the UI looked alive while every API call failed with 401.
#
# This watchdog runs the API as a genuinely detached process and restarts it
# whenever it disappears. Start it with:
#
#   powershell -WindowStyle Hidden -File backend\watch-api.ps1
#
# It writes its own log to backend\data\watchdog.log.

$ErrorActionPreference = 'Continue'

$backend = $PSScriptRoot
if (-not $backend) { $backend = (Get-Location).Path }
$bin = Join-Path $backend 'bin\crm-server.exe'
$logDir = Join-Path $backend 'data'
$outLog = Join-Path $logDir 'api.out.log'
$errLog = Join-Path $logDir 'api.err.log'
$logFile = Join-Path $logDir 'watchdog.log'

if (-not (Test-Path $logDir)) { New-Item -ItemType Directory -Path $logDir | Out-Null }

function Write-Log([string]$msg) {
    $line = "[{0}] {1}" -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'), $msg
    Add-Content -Path $logFile -Value $line -Encoding utf8
}

# The API is built from source before it runs; do it once up front.
Write-Log 'watchdog starting; building server...'
Push-Location $backend
try {
    & go build -o $bin .\cmd\server
    if ($LASTEXITCODE -ne 0) { Write-Log 'BUILD FAILED' } else { Write-Log 'build ok' }
} catch {
    Write-Log ("build error: " + $_.Exception.Message)
} finally {
    Pop-Location
}

# Start-Process fails when the environment holds both HTTPS_PROXY and https_proxy.
foreach ($v in 'https_proxy', 'http_proxy', 'no_proxy', 'all_proxy') {
    if (Test-Path "Env:$v") { Remove-Item "Env:$v" }
}

function Start-Api {
    # Start-Process cannot redirect into a file another process still holds open,
    # so every launch writes to its own timestamped log. Without this the second
    # restart silently failed and the API stayed down.
    $stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
    $o = Join-Path $logDir "api-$stamp.out.log"
    $e = Join-Path $logDir "api-$stamp.err.log"
    try {
        $p = Start-Process -FilePath $bin `
            -ArgumentList '-env', '.env' `
            -WorkingDirectory $backend `
            -RedirectStandardOutput $o `
            -RedirectStandardError $e `
            -WindowStyle Hidden -PassThru -ErrorAction Stop
        Write-Log ("started api pid=" + $p.Id + " out=" + (Split-Path $o -Leaf))
        return $p
    } catch {
        Write-Log ("start failed: " + $_.Exception.Message)
        return $null
    }
}

$proc = Start-Api
Write-Log 'watchdog running.'

function Test-ApiAlive {
    try {
        $r = Invoke-WebRequest -Uri 'http://localhost:8080/api/health' -UseBasicParsing -TimeoutSec 5
        return ($r.StatusCode -eq 200)
    } catch {
        return $false
    }
}

while ($true) {
    Start-Sleep -Seconds 5
    # The process may be gone, or it may be alive but wedged. Treat a dead
    # health endpoint as a failure too, so the API always answers.
    $gone = ($null -eq $proc) -or $proc.HasExited
    $wedged = (-not $gone) -and (-not (Test-ApiAlive))
    if ($gone -or $wedged) {
        $why = if ($gone) { 'exited' } else { 'health check failed' }
        Write-Log "api $why; restarting"
        if (-not $gone) { try { Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue } catch { } }
        Start-Sleep -Seconds 1
        # Rebuild first: the source may have been edited since the last run.
        Push-Location $backend
        try { & go build -o $bin .\cmd\server 2>&1 | Out-Null } catch { }
        finally { Pop-Location }
        $proc = Start-Api
    }
}
