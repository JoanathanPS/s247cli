<#
.SYNOPSIS
  Installs s247cli from GitHub releases into a user directory (no admin needed).
.EXAMPLE
  irm https://raw.githubusercontent.com/JoanathanPS/s247cli/main/scripts/install.ps1 | iex
.EXAMPLE
  .\install.ps1 -Version v0.1.0
.NOTES
  S247_VERSION and S247_INSTALL_DIR work like -Version and -InstallDir.
  Default directory: %LOCALAPPDATA%\s247cli\bin
#>
param(
  [string]$Version = $env:S247_VERSION,
  [string]$InstallDir = $env:S247_INSTALL_DIR
)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$repo = 'JoanathanPS/s247cli'
if (-not $InstallDir) { $InstallDir = Join-Path $env:LOCALAPPDATA 's247cli\bin' }

$arch = switch ($env:PROCESSOR_ARCHITECTURE) {
  'AMD64' { 'amd64' }
  'ARM64' { 'arm64' }
  default { throw "Unsupported CPU: $($env:PROCESSOR_ARCHITECTURE)" }
}
# A 32-bit PowerShell on 64-bit Windows reports x86 here and in PROCESSOR_ARCHITEW6432.
if ($env:PROCESSOR_ARCHITEW6432 -eq 'AMD64') { $arch = 'amd64' }
if ($env:PROCESSOR_ARCHITEW6432 -eq 'ARM64') { $arch = 'arm64' }

if (-not $Version -or $Version -eq 'latest') {
  try {
    $rel = Invoke-RestMethod -Uri "https://api.github.com/repos/$repo/releases/latest" -Headers @{ 'User-Agent' = 's247cli-install' }
  } catch {
    throw 'Could not read the latest release (none published yet, or GitHub is unreachable).'
  }
  $Version = $rel.tag_name
}
$tag = 'v' + $Version.TrimStart('v')   # release tags have a leading v
$num = $tag.Substring(1)               # archive names do not

# Must match name_template in .goreleaser.yaml.
$asset = "s247cli_${num}_windows_${arch}.zip"
$base = "https://github.com/$repo/releases/download/$tag"

$tmp = Join-Path ([IO.Path]::GetTempPath()) ("s247cli-" + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
  Write-Host "Downloading $asset ($tag)"
  Invoke-WebRequest -Uri "$base/$asset" -OutFile (Join-Path $tmp $asset) -UseBasicParsing
  Invoke-WebRequest -Uri "$base/checksums.txt" -OutFile (Join-Path $tmp 'checksums.txt') -UseBasicParsing

  $want = $null
  foreach ($line in Get-Content (Join-Path $tmp 'checksums.txt')) {
    $parts = $line -split '\s+', 2
    if ($parts.Count -eq 2 -and $parts[1].Trim().TrimStart('*') -eq $asset) { $want = $parts[0].ToLower() }
  }
  if (-not $want) { throw "$asset is not listed in checksums.txt" }
  $got = (Get-FileHash -Algorithm SHA256 -Path (Join-Path $tmp $asset)).Hash.ToLower()
  if ($got -ne $want) { throw "SHA-256 mismatch for $asset (expected $want, got $got)" }
  Write-Host 'SHA-256 verified'

  Expand-Archive -Path (Join-Path $tmp $asset) -DestinationPath (Join-Path $tmp 'out') -Force
  New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
  Copy-Item -Path (Join-Path $tmp 'out\s247cli.exe') -Destination (Join-Path $InstallDir 's247cli.exe') -Force
  Write-Host "Installed $(Join-Path $InstallDir 's247cli.exe')"
} finally {
  Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}

$onPath = ($env:Path -split ';') -contains $InstallDir
if (-not $onPath) {
  Write-Host ''
  Write-Host "$InstallDir is not on your PATH. Add it for your user (no admin needed):"
  Write-Host "  [Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path','User') + ';$InstallDir', 'User')"
  Write-Host 'Then open a new terminal.'
}
Write-Host ''
Write-Host 'Next: s247cli version; s247cli auth login --dc <dc>'
