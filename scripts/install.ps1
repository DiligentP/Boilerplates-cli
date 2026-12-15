# Installs the latest boil release (private repo: requires `gh auth login`).
# Usage: gh api repos/DiligentP/Boilerplates/contents/scripts/install.ps1 -H "Accept: application/vnd.github.raw" | Out-String | iex
$ErrorActionPreference = 'Stop'

$repo = 'DiligentP/Boilerplates'
$dir = if ($env:BOIL_INSTALL_DIR) { $env:BOIL_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'boil\bin' }

if (-not (Get-Command gh -ErrorAction SilentlyContinue)) {
    throw 'gh CLI is required (https://cli.github.com). Run `gh auth login` after installing.'
}

$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$asset = "boil_windows_$arch.exe"

New-Item -ItemType Directory -Force $dir | Out-Null
gh release download --repo $repo --pattern $asset --dir $dir --clobber
if ($LASTEXITCODE -ne 0) { throw 'download failed' }
Move-Item -Force (Join-Path $dir $asset) (Join-Path $dir 'boil.exe')

$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($userPath -split ';') -notcontains $dir) {
    [Environment]::SetEnvironmentVariable('Path', ($userPath.TrimEnd(';') + ';' + $dir), 'User')
    Write-Host "Added $dir to user PATH. Open a new terminal to use it."
}
Write-Host "Installed: $(Join-Path $dir 'boil.exe')"
