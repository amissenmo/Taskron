# Restart the CRM API as a detached background process.
#
# The API used to be started from a shell, so it died whenever that shell closed and
# the login page then reported a server error. This script builds the binary and
# starts it with no parent terminal, so it keeps running after the session ends.
#
# Usage:  powershell -File backend\restart-api.ps1

$ErrorActionPreference = 'Stop'

# The script lives in backend\, so the Go module root is the script's own folder.
$backend = $PSScriptRoot
if (-not $backend) { $backend = (Get-Location).Path }
$bin = Join-Path $backend 'bin\crm-server.exe'
$logDir = Join-Path $backend 'data'
$outLog = Join-Path $logDir 'api.out.log'
$errLog = Join-Path $logDir 'api.err.log'

if (-not (Test-Path $logDir)) { New-Item -ItemType Directory -Path $logDir | Out-Null }

Write-Host '[1/3] building...'
Push-Location $backend
try {
    & go build -o $bin .\cmd\server
    if ($LASTEXITCODE -ne 0) { throw 'build failed' }
} finally {
    Pop-Location
}

Write-Host '[2/3] stopping the old instance...'
Get-Process -Name 'crm-server' -ErrorAction SilentlyContinue | ForEach-Object {
    try { Stop-Process -Id $_.Id -Force -ErrorAction Stop } catch { }
}
Start-Sleep -Milliseconds 700

# A duplicated proxy variable in the environment makes Start-Process throw on Windows,
# so clear the lowercase aliases before launching.
foreach ($v in 'https_proxy', 'http_proxy', 'no_proxy', 'all_proxy') {
    if (Test-Path "Env:$v") { Remove-Item "Env:$v" }
}

Write-Host '[3/3] starting detached...'
$p = Start-Process -FilePath $bin `
    -ArgumentList '-env', '.env' `
    -WorkingDirectory $backend `
    -RedirectStandardOutput $outLog `
    -RedirectStandardError $errLog `
    -WindowStyle Hidden -PassThru

Start-Sleep -Seconds 3
if ($p.HasExited) {
    Write-Host 'FAILED TO START — see data\api.err.log' -ForegroundColor Red
    if (Test-Path $errLog) { Get-Content $errLog -Tail 20 }
    exit 1
}
Write-Host "running, pid=$($p.Id)"

Write-Host ''
Write-Host 'checking health...'
try {
    $r = Invoke-WebRequest -Uri 'http://localhost:8080/api/health' -UseBasicParsing -TimeoutSec 10
    Write-Host "api=$($r.StatusCode)"
} catch {
    Write-Host "api unreachable: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}
