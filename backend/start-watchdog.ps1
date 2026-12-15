# Launch the API watchdog fully detached from the current shell.
#
# Running `powershell -File watch-api.ps1` directly ties the watchdog to the calling
# terminal, so it dies when that terminal closes. This helper detaches it.
#
# Usage:  powershell -NoProfile -ExecutionPolicy Bypass -File backend\start-watchdog.ps1

$backend = $PSScriptRoot
if (-not $backend) { $backend = (Get-Location).Path }
$logDir = Join-Path $backend 'data'
if (-not (Test-Path $logDir)) { New-Item -ItemType Directory -Path $logDir | Out-Null }

# Start-Process fails when the environment holds both HTTPS_PROXY and https_proxy.
foreach ($v in 'https_proxy', 'http_proxy', 'no_proxy', 'all_proxy') {
    if (Test-Path "Env:$v") { Remove-Item "Env:$v" }
}

$watch = Join-Path $backend 'watch-api.ps1'
$out = Join-Path $logDir 'watchdog.out.log'
$err = Join-Path $logDir 'watchdog.err.log'

$cmd = @(
    '-NoProfile'
    '-ExecutionPolicy', 'Bypass'
    '-WindowStyle', 'Hidden'
    '-File', $watch
)

$p = Start-Process -FilePath (Get-Process -Id $PID).Path `
    -ArgumentList $cmd `
    -WorkingDirectory $backend `
    -RedirectStandardOutput $out `
    -RedirectStandardError $err `
    -WindowStyle Hidden -PassThru

Start-Sleep -Seconds 6
if ($p.HasExited) {
    Write-Output 'watchdog failed to start; see backend\data\watchdog.err.log'
    if (Test-Path $err) { Get-Content $err -Tail 20 }
    exit 1
}
Write-Output "watchdog running, pid=$($p.Id)"

$api = Get-Process -Name 'crm-server' -ErrorAction SilentlyContinue
if ($api) { Write-Output ("api running, pid=" + ($api | Select-Object -First 1).Id) }
else { Write-Output 'api not running yet (check backend\data\watchdog.log)' }
