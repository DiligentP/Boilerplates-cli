# Installs the latest boil release from GitHub Releases.
# Usage: irm https://github.com/DiligentP/Boilerplates-cli/releases/latest/download/install.ps1 | iex
# Env:   BOIL_VERSION      release tag to install (default: latest), e.g. v0.3.2
#        BOIL_INSTALL_DIR  install directory (default: %LOCALAPPDATA%\boil\bin)
$ErrorActionPreference = 'Stop'

$repo = 'DiligentP/Boilerplates-cli'
$dir = if ($env:BOIL_INSTALL_DIR) { $env:BOIL_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'boil\bin' }

$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$asset = "boil_windows_$arch.exe"
$url = if ($env:BOIL_VERSION) {
    "https://github.com/$repo/releases/download/$($env:BOIL_VERSION)/$asset"
} else {
    "https://github.com/$repo/releases/latest/download/$asset"
}

New-Item -ItemType Directory -Force $dir | Out-Null
$target = Join-Path $dir 'boil.exe'
$tmp = Join-Path $dir 'boil.exe.download'
try {
    Invoke-WebRequest -Uri $url -OutFile $tmp -UseBasicParsing
} catch {
    Remove-Item -Force $tmp -ErrorAction SilentlyContinue
    throw "download failed: $url"
}
Move-Item -Force $tmp $target

$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($userPath -split ';') -notcontains $dir) {
    [Environment]::SetEnvironmentVariable('Path', ($userPath.TrimEnd(';') + ';' + $dir), 'User')
    Write-Host "Added $dir to user PATH. Open a new terminal to use it."
}
Write-Host "Installed: $target"
