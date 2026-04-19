[CmdletBinding()]
param(
    [int]$BackendPort = 3000,
    [string]$LogDir = ".\logs"
)

$ErrorActionPreference = 'Stop'

function Assert-Command {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Name,
        [Parameter(Mandatory = $true)]
        [string]$InstallHint
    )

    if (-not (Get-Command $Name -ErrorAction SilentlyContinue)) {
        throw "Required command '$Name' was not found. $InstallHint"
    }
}

function New-EncodedCommand {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Command
    )

    return [Convert]::ToBase64String([Text.Encoding]::Unicode.GetBytes($Command))
}

$repoRoot = $PSScriptRoot
if (-not $repoRoot) {
    $repoRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
}

$webRoot = Join-Path $repoRoot 'web'
$resolvedLogDir = if ([IO.Path]::IsPathRooted($LogDir)) {
    $LogDir
} else {
    Join-Path $repoRoot $LogDir
}

if (-not (Test-Path -LiteralPath $repoRoot)) {
    throw "Repository root does not exist: $repoRoot"
}

if (-not (Test-Path -LiteralPath $webRoot)) {
    throw "Frontend directory was not found: $webRoot"
}

Assert-Command -Name 'powershell.exe' -InstallHint 'Please make sure Windows PowerShell is available.'
Assert-Command -Name 'go' -InstallHint 'Please install Go first and make sure go is in PATH.'
Assert-Command -Name 'bun' -InstallHint 'Please install Bun first and make sure bun is in PATH.'

if (-not (Test-Path -LiteralPath $resolvedLogDir)) {
    New-Item -ItemType Directory -Path $resolvedLogDir -Force | Out-Null
}

$backendWindowTitle = "new-api backend"
$frontendWindowTitle = "new-api frontend"

$backendCommand = @"
`$Host.UI.RawUI.WindowTitle = '$backendWindowTitle'
Set-Location -LiteralPath '$repoRoot'
Write-Host 'Starting backend...' -ForegroundColor Cyan
Write-Host 'Working directory: $repoRoot'
Write-Host 'Command: go run . --port $BackendPort --log-dir $resolvedLogDir'
go run . --port $BackendPort --log-dir '$resolvedLogDir'
"@

$frontendCommand = @"
`$Host.UI.RawUI.WindowTitle = '$frontendWindowTitle'
Set-Location -LiteralPath '$webRoot'
if (-not (Test-Path -LiteralPath 'node_modules')) {
    Write-Warning 'web\node_modules was not found. Run bun install in the web directory before the first start.'
}
Write-Host 'Starting frontend...' -ForegroundColor Green
Write-Host 'Working directory: $webRoot'
Write-Host 'Command: bun run dev'
bun run dev
"@

Start-Process -FilePath 'powershell.exe' -WorkingDirectory $repoRoot -ArgumentList @(
    '-NoExit',
    '-ExecutionPolicy', 'Bypass',
    '-EncodedCommand', (New-EncodedCommand -Command $backendCommand)
) | Out-Null

Start-Sleep -Milliseconds 300

Start-Process -FilePath 'powershell.exe' -WorkingDirectory $webRoot -ArgumentList @(
    '-NoExit',
    '-ExecutionPolicy', 'Bypass',
    '-EncodedCommand', (New-EncodedCommand -Command $frontendCommand)
) | Out-Null

Write-Host "Started two separate windows:" -ForegroundColor Yellow
Write-Host "1. $backendWindowTitle"
Write-Host "2. $frontendWindowTitle"
Write-Host ""
Write-Host "Backend default URL: http://localhost:$BackendPort"
Write-Host "Frontend dev URL: check the Vite output in the frontend window (usually http://localhost:5173)"
