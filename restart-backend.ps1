[CmdletBinding(SupportsShouldProcess = $true)]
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

function Get-ListeningProcessIds {
    param(
        [Parameter(Mandatory = $true)]
        [int]$Port
    )

    $netTcpCommand = Get-Command 'Get-NetTCPConnection' -ErrorAction SilentlyContinue
    if ($netTcpCommand) {
        return @(Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue |
            Select-Object -ExpandProperty OwningProcess -Unique)
    }

    $pattern = "^\s*TCP\s+\S+:$Port\s+\S+\s+LISTENING\s+(\d+)\s*$"
    return @(netstat -ano | Select-String -Pattern $pattern | ForEach-Object {
            if ($_.Matches.Count -gt 0) {
                [int]$_.Matches[0].Groups[1].Value
            }
        } | Select-Object -Unique)
}

$repoRoot = $PSScriptRoot
if (-not $repoRoot) {
    $repoRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
}

$resolvedLogDir = if ([IO.Path]::IsPathRooted($LogDir)) {
    $LogDir
} else {
    Join-Path $repoRoot $LogDir
}

if (-not (Test-Path -LiteralPath $repoRoot)) {
    throw "Repository root does not exist: $repoRoot"
}

Assert-Command -Name 'powershell.exe' -InstallHint 'Please make sure Windows PowerShell is available.'
Assert-Command -Name 'go' -InstallHint 'Please install Go first and make sure go is in PATH.'

if (-not (Test-Path -LiteralPath $resolvedLogDir)) {
    New-Item -ItemType Directory -Path $resolvedLogDir -Force | Out-Null
}

$backendWindowTitle = "new-api backend"
$backendCommand = @"
`$Host.UI.RawUI.WindowTitle = '$backendWindowTitle'
Set-Location -LiteralPath '$repoRoot'
Write-Host 'Restarting backend...' -ForegroundColor Cyan
Write-Host 'Working directory: $repoRoot'
Write-Host 'Command: go run . --port $BackendPort --log-dir $resolvedLogDir'
go run . --port $BackendPort --log-dir '$resolvedLogDir'
"@

$listeningPids = Get-ListeningProcessIds -Port $BackendPort
if ($listeningPids.Count -eq 0) {
    Write-Host "No listening process was found on port $BackendPort."
} else {
    foreach ($processId in $listeningPids) {
        $process = Get-Process -Id $processId -ErrorAction SilentlyContinue
        $processLabel = if ($process) {
            "$($process.ProcessName) (PID $processId)"
        } else {
            "PID $processId"
        }

        if ($PSCmdlet.ShouldProcess($processLabel, "Stop process on port $BackendPort")) {
            Stop-Process -Id $processId -Force
            Write-Host "Stopped $processLabel"
        }
    }

    Start-Sleep -Milliseconds 500
}

if ($PSCmdlet.ShouldProcess("backend window", "Start backend on port $BackendPort")) {
    Start-Process -FilePath 'powershell.exe' -WorkingDirectory $repoRoot -ArgumentList @(
        '-NoExit',
        '-ExecutionPolicy', 'Bypass',
        '-EncodedCommand', (New-EncodedCommand -Command $backendCommand)
    ) | Out-Null

    Write-Host "Started backend in a new PowerShell window."
    Write-Host "Backend default URL: http://localhost:$BackendPort"
}
