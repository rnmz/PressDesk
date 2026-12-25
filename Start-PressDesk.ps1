# Local development only. No system PostgreSQL service or accounts are changed.
param([int]$Port=8080, [int]$DatabasePort=55438)
$ErrorActionPreference = 'Stop'
$root = $PSScriptRoot
$homeDir = Join-Path $env:LOCALAPPDATA 'PressDesk'
$cluster = Join-Path $homeDir 'postgres'
$passwordFile = Join-Path $homeDir 'pg-password'
$env:PATH = "$env:ProgramFiles\PostgreSQL\18\bin;$env:PATH"
function Assert-PressDeskExit {
    if ($LASTEXITCODE -ne 0) { throw "PressDesk startup failed ($LASTEXITCODE)" }
}
New-Item -ItemType Directory -Force -Path $homeDir | Out-Null
Push-Location $root
$started = $false
try {
    Set-Location frontend
    if (!(Test-Path node_modules/.bin/vite.cmd)) {
        if (Get-Command pnpm.cmd -ErrorAction SilentlyContinue) {
            pnpm.cmd install --frozen-lockfile
        } else {
            npx.cmd --yes pnpm@11.25.0 install --frozen-lockfile
        }
        Assert-PressDeskExit
    }
    npm.cmd run build
    Assert-PressDeskExit
    Set-Location ../backend
    $binary = Join-Path $homeDir 'pressdesk.exe'
    go build -o $binary .
    Assert-PressDeskExit
    if (!(Test-Path (Join-Path $cluster 'PG_VERSION'))) {
        [guid]::NewGuid().ToString('N') | Set-Content -Encoding ascii $passwordFile
        initdb -D $cluster -U pressdesk --pwfile=$passwordFile -A scram-sha-256 -E UTF8 --locale=C
        Assert-PressDeskExit
    }
    pg_ctl -D $cluster -l (Join-Path $homeDir 'postgres.log') -o "-h 127.0.0.1 -p $DatabasePort" start
    Assert-PressDeskExit
    $started = $true
    $env:PRESSDESK_DATABASE_URL = "postgres://pressdesk:$(Get-Content $passwordFile)@127.0.0.1:$DatabasePort/postgres?sslmode=disable"
    $env:PRESSDESK_DATA_DIR = Join-Path $homeDir 'data'
    $env:PRESSDESK_HTTP_ADDR = "127.0.0.1:$Port"
    $env:PRESSDESK_WEB_DIR = Join-Path $root 'frontend\dist'
    $env:PRESSDESK_ENV = 'development'
    $env:PRESSDESK_SETUP_TOKEN = [guid]::NewGuid().ToString('N')
    Write-Host "PressDesk http://127.0.0.1:$Port"
    Write-Host "First installation only - setup code: $env:PRESSDESK_SETUP_TOKEN"
    & $binary
    Assert-PressDeskExit
} finally {
    if ($started) { pg_ctl -D $cluster stop }
    Pop-Location
}

