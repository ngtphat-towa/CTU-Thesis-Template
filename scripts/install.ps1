<#
.SYNOPSIS
    Install the ctu-thesis binary from GitHub Releases (Windows only).

.DESCRIPTION
    Detects the CPU architecture, downloads the matching release archive and
    SHA256SUMS from GitHub Releases, verifies the SHA256 checksum, and
    installs ctu-thesis.exe to a user-writable directory. It never installs
    anything system-wide and never generates a thesis project. On Linux/macOS
    run scripts/install.sh instead.

.PARAMETER Version
    Release version to install, with or without a leading "v"
    (default: latest release, or $env:CTU_THESIS_VERSION).

.PARAMETER InstallDir
    Install directory (default: $env:CTU_THESIS_INSTALL_DIR, otherwise
    %LOCALAPPDATA%\Programs\ctu-thesis).

.PARAMETER ReleaseBaseUrl
    Release base URL downloads are taken from (default:
    $env:CTU_THESIS_RELEASE_BASE_URL, otherwise the project's GitHub releases).

.EXAMPLE
    .\scripts\install.ps1
    .\scripts\install.ps1 -Version 1.2.3
#>
[CmdletBinding()]
param(
    [string]$Version = $env:CTU_THESIS_VERSION,
    [string]$InstallDir = $env:CTU_THESIS_INSTALL_DIR,
    [string]$ReleaseBaseUrl = $env:CTU_THESIS_RELEASE_BASE_URL,
    [switch]$Check,
    [switch]$Force,
    [switch]$Help
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
# GitHub requires TLS 1.2; older Windows PowerShell defaults may not enable it.
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

$Repo = 'phatngth-dev/CTU-Thesis-Template'

if ($Help) {
    Get-Help $MyInvocation.MyCommand.Path -Full
    return
}

function Fail {
    param([Parameter(Mandatory = $true)][string]$Message)
    throw $Message
}

# --- Detect architecture ----------------------------------------------------
$archRaw = $env:PROCESSOR_ARCHITECTURE
if ([string]::IsNullOrWhiteSpace($archRaw)) {
    $archRaw = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()
}

switch -Regex ($archRaw) {
    '^(AMD64|x64)$'  { $Arch = 'amd64' }
    '^(ARM64|Arm64|arm64)$' { $Arch = 'arm64' }
    '^(x86|I386)$'   { Fail '32-bit Windows is not supported; the amd64/arm64 releases need a 64-bit Windows.' }
    default          { Fail "Unsupported architecture: $archRaw (expected AMD64 or ARM64)." }
}

# --- Defaults / overrides ---------------------------------------------------
if ([string]::IsNullOrWhiteSpace($ReleaseBaseUrl)) {
    $ReleaseBaseUrl = "https://github.com/$Repo/releases"
}
$ReleaseBaseUrl = $ReleaseBaseUrl.TrimEnd('/')

if ([string]::IsNullOrWhiteSpace($InstallDir)) {
    if (-not [string]::IsNullOrWhiteSpace($env:LOCALAPPDATA)) {
        $InstallDir = Join-Path $env:LOCALAPPDATA 'Programs\ctu-thesis'
    } else {
        $InstallDir = Join-Path $HOME 'AppData\Local\Programs\ctu-thesis'
    }
}

if (-not [string]::IsNullOrWhiteSpace($Version)) {
    $Version = $Version.Trim().TrimStart('v')
}

$TempDir = Join-Path ([System.IO.Path]::GetTempPath()) ("ctu-thesis-install-" + [guid]::NewGuid().ToString('N'))

try {
    New-Item -ItemType Directory -Path $TempDir -Force | Out-Null

    # --- Resolve version ----------------------------------------------------
    if ([string]::IsNullOrWhiteSpace($Version)) {
        # Derive owner/repo from a github.com ".../<owner>/<repo>/releases"
        # base so the "latest" lookup follows -ReleaseBaseUrl overrides.
        if ($ReleaseBaseUrl -match '^https?://github\.com/([^/]+/[^/]+)/releases$') {
            $apiRepo = $Matches[1]
            $apiUrl = "https://api.github.com/repos/$apiRepo/releases/latest"
        } else {
            Fail "No version given and the latest release cannot be resolved from a non-GitHub base URL ($ReleaseBaseUrl); pass -Version or set CTU_THESIS_VERSION."
        }
        Write-Host "Resolving the latest ctu-thesis release from $apiUrl ..."
        $headers = @{ 'User-Agent' = 'ctu-thesis-installer' }
        $latest = Invoke-RestMethod -Uri $apiUrl -Headers $headers
        if ([string]::IsNullOrWhiteSpace($latest.tag_name)) {
            Fail 'Could not determine the latest release version from the GitHub API response.'
        }
        $Version = $latest.tag_name.TrimStart('v')
    }
    if ($Version -notmatch '^[0-9A-Za-z.+\-]+$') {
        Fail "Invalid version: '$Version' (expected e.g. 1.2.3)."
    }

    # --- Already-installed / update check -----------------------------------
    $installedVersion = $null
    $existingBinary = Join-Path $InstallDir 'ctu-thesis.exe'
    if (Test-Path -LiteralPath $existingBinary) {
        try {
            $firstLine = (& $existingBinary version 2>$null | Select-Object -First 1)
            if ($firstLine) { $installedVersion = (($firstLine.Trim() -split '\s+')[-1]).Trim() }
        } catch { $installedVersion = $null }
    }
    if ($Check) {
        if (-not $installedVersion) {
            Write-Host "not installed (latest available: $Version)"
            exit 3
        } elseif ($installedVersion -eq $Version) {
            Write-Host "ctu-thesis $Version is the latest version"
            exit 0
        } else {
            Write-Host "update available: installed $installedVersion, latest $Version"
            exit 3
        }
    }
    $forceRequested = $Force.IsPresent -or ($env:CTU_THESIS_FORCE -eq '1')
    if ($installedVersion -eq $Version -and -not $forceRequested) {
        Write-Host "ctu-thesis $Version is already installed at $existingBinary (use -Force to reinstall)"
        return
    }
    if ($installedVersion) {
        Write-Host "Updating ctu-thesis $installedVersion -> $Version ..."
    }

    $Archive = "ctu-thesis_${Version}_windows_${Arch}.zip"
    $ArchiveUrl = "$ReleaseBaseUrl/download/v$Version/$Archive"
    $SumsUrl = "$ReleaseBaseUrl/download/v$Version/SHA256SUMS"
    $ArchivePath = Join-Path $TempDir $Archive
    $SumsPath = Join-Path $TempDir 'SHA256SUMS'

    # --- Download + verify --------------------------------------------------
    Write-Host "Downloading $Archive"
    Write-Host "  from $ArchiveUrl"
    try {
        Invoke-WebRequest -Uri $ArchiveUrl -OutFile $ArchivePath -UseBasicParsing
    } catch {
        Fail "Download failed: $ArchiveUrl ($($_.Exception.Message)). Check the version exists under $ReleaseBaseUrl/download/v$Version/."
    }

    Write-Host "Downloading SHA256SUMS"
    Write-Host "  from $SumsUrl"
    try {
        Invoke-WebRequest -Uri $SumsUrl -OutFile $SumsPath -UseBasicParsing
    } catch {
        Fail "Download failed: $SumsUrl ($($_.Exception.Message))."
    }

    $expectedHash = $null
    foreach ($line in (Get-Content -LiteralPath $SumsPath)) {
        $parts = $line.Trim() -split '\s+'
        if ($parts.Count -ge 2) {
            $name = $parts[1].TrimStart('*')
            if ($name -eq $Archive) {
                $expectedHash = $parts[0]
                break
            }
        }
    }
    if ([string]::IsNullOrWhiteSpace($expectedHash)) {
        Fail "No SHA256SUMS entry found for $Archive; refusing to install an unverified archive."
    }

    $actualHash = (Get-FileHash -LiteralPath $ArchivePath -Algorithm SHA256).Hash
    if ($expectedHash.ToLowerInvariant() -ne $actualHash.ToLowerInvariant()) {
        Fail ("Checksum mismatch for {0}:`n  expected (SHA256SUMS): {1}`n  actual   (downloaded): {2}`nRefusing to install. Re-run the installer; if this persists, report it upstream." -f $Archive, $expectedHash.ToLowerInvariant(), $actualHash.ToLowerInvariant())
    }
    Write-Host "Checksum verified: $($actualHash.ToLowerInvariant())"

    # --- Extract + install --------------------------------------------------
    $ExtractDir = Join-Path $TempDir 'extract'
    New-Item -ItemType Directory -Path $ExtractDir -Force | Out-Null
    Expand-Archive -LiteralPath $ArchivePath -DestinationPath $ExtractDir -Force

    $binary = Get-ChildItem -LiteralPath $ExtractDir -Recurse -Filter 'ctu-thesis.exe' -File |
        Select-Object -First 1
    if ($null -eq $binary) {
        Fail "The ctu-thesis.exe binary was not found inside $Archive."
    }

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    $staged = Join-Path $InstallDir ".ctu-thesis.tmp.$PID.exe"
    $dest = Join-Path $InstallDir 'ctu-thesis.exe'
    Copy-Item -LiteralPath $binary.FullName -Destination $staged -Force
    Move-Item -LiteralPath $staged -Destination $dest -Force

    Write-Host "`nInstalled ctu-thesis $Version to $dest"
    try {
        $versionOutput = & $dest version 2>$null
        if ($LASTEXITCODE -eq 0 -and $versionOutput) {
            Write-Host 'Installed binary reports:'
            $versionOutput | Select-Object -First 5 | ForEach-Object { Write-Host "  $_" }
        } else {
            Write-Warning "The installed binary did not run successfully; check $dest manually."
        }
    } catch {
        Write-Warning "The installed binary did not run successfully; check $dest manually."
    }

    # --- PATH guidance ------------------------------------------------------
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $pathEntries = @()
    if (-not [string]::IsNullOrWhiteSpace($userPath)) {
        $pathEntries = $userPath -split ';'
    }

    if ($pathEntries -contains $InstallDir) {
        Write-Host "`n$InstallDir is already on your user PATH."
    } else {
        Write-Host "`n$InstallDir is not on your user PATH yet. Add it (user scope, no elevated prompt needed):"
        Write-Host '  $p = [Environment]::GetEnvironmentVariable("Path", "User")'
        Write-Host "  [Environment]::SetEnvironmentVariable('Path', `$p + ';$InstallDir', 'User')"
        Write-Host '  Then open a new terminal so the updated PATH takes effect.'
    }

    Write-Host "`nNext steps:"
    Write-Host '  ctu-thesis version   # confirm the installed versions'
    Write-Host '  ctu-thesis doctor    # check Typst and fonts (Typst is needed to build a thesis)'
} finally {
    if (Test-Path -LiteralPath $TempDir) {
        Remove-Item -LiteralPath $TempDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}
