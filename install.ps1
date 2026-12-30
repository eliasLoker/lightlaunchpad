param(
    [string]$Archive = "",
    [string]$Checksums = ""
)

$ErrorActionPreference = "Stop"
$Repo = "eliasLoker/lightlaunchpad"
$BinaryName = "lightlaunchpad.exe"

function Get-Sha256 {
    param([string]$Path)
    return (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.ToLowerInvariant()
}

function Read-Checksums {
    param([string]$Path)
    $entries = @{}
    foreach ($line in [System.IO.File]::ReadAllLines($Path)) {
        $trimmed = $line.Trim()
        if ($trimmed -eq "") {
            continue
        }
        $parts = $trimmed -split "\s+", 2
        if ($parts.Count -ne 2) {
            throw "invalid checksum line: $line"
        }
        $hash = $parts[0].ToLowerInvariant()
        if ($hash -notmatch "^[0-9a-f]{64}$") {
            throw "invalid checksum line: $line"
        }
        $name = $parts[1].Trim()
        if ($name.StartsWith("*")) {
            $name = $name.Substring(1)
        }
        if ($entries.ContainsKey($name)) {
            throw "duplicate checksum entry: $name"
        }
        $entries[$name] = $hash
    }
    return $entries
}

function Add-ToUserPath {
    param([string]$Dir)
    $current = [Environment]::GetEnvironmentVariable("Path", "User")
    $normalized = $Dir.TrimEnd([char]92)
    if ($current) {
        foreach ($part in ($current -split ";")) {
            $candidate = $part.Trim().Trim([char]34)
            if ($candidate -eq "") {
                continue
            }
            $expanded = [Environment]::ExpandEnvironmentVariables($candidate).TrimEnd([char]92)
            if ($expanded -ieq $normalized) {
                return $false
            }
        }
    }
    if ([string]::IsNullOrWhiteSpace($current)) {
        $updated = $Dir
    } elseif ($current.EndsWith(";")) {
        $updated = $current + $Dir
    } else {
        $updated = $current + ";" + $Dir
    }
    [Environment]::SetEnvironmentVariable("Path", $updated, "User")
    return $true
}

function Get-WindowsAssetArch {
    $arch = [string]$env:PROCESSOR_ARCHITECTURE
    if (-not [string]::IsNullOrWhiteSpace($env:PROCESSOR_ARCHITEW6432)) {
        $arch = [string]$env:PROCESSOR_ARCHITEW6432
    }
    switch ($arch.ToUpperInvariant()) {
        "AMD64" { return "amd64" }
        "ARM64" { return "arm64" }
        default { throw "unsupported Windows architecture: $arch" }
    }
}

function Save-File {
    param([string]$Uri, [string]$Path)
    if ($PSVersionTable.PSVersion.Major -lt 6) {
        Invoke-WebRequest -UseBasicParsing -Uri $Uri -OutFile $Path
    } else {
        Invoke-WebRequest -Uri $Uri -OutFile $Path
    }
}

function Send-EnvironmentChanged {
    try {
        if (-not ("LightLaunchpad.NativeMethods" -as [type])) {
            Add-Type -Namespace LightLaunchpad -Name NativeMethods -MemberDefinition '[System.Runtime.InteropServices.DllImport("user32.dll", SetLastError = true, CharSet = System.Runtime.InteropServices.CharSet.Auto)] public static extern System.IntPtr SendMessageTimeout(System.IntPtr hWnd, uint Msg, System.IntPtr wParam, string lParam, uint fuFlags, uint uTimeout, out System.IntPtr lpdwResult);'
        }
        $result = [System.IntPtr]::Zero
        [void][LightLaunchpad.NativeMethods]::SendMessageTimeout([System.IntPtr]0xffff, 0x001A, [System.IntPtr]::Zero, "Environment", 2, 5000, [ref]$result)
    } catch {
        return
    }
}

$downloadDir = $null
try {
    if ([string]::IsNullOrWhiteSpace($Archive)) {
        $downloadDir = Join-Path ([System.IO.Path]::GetTempPath()) ("llp-download-" + [Guid]::NewGuid().ToString("N"))
        New-Item -ItemType Directory -Path $downloadDir -Force | Out-Null
        if ($PSVersionTable.PSVersion.Major -lt 6) {
            [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
        }
        $headers = @{
            "Accept" = "application/vnd.github+json"
            "User-Agent" = "lightlaunchpad-installer"
        }
        $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers $headers
        $tag = [string]$release.tag_name
        if ($tag -notmatch "^v?[0-9]+\.[0-9]+\.[0-9]+$") {
            throw "could not determine the latest release"
        }
        $version = $tag -replace "^v", ""
        $assetArch = Get-WindowsAssetArch
        $name = "lightlaunchpad_${version}_windows_${assetArch}.zip"
        $baseUrl = "https://github.com/$Repo/releases/download/$tag"
        $Archive = Join-Path $downloadDir $name
        Save-File -Uri "$baseUrl/$name" -Path $Archive
        $Checksums = Join-Path $downloadDir "checksums.txt"
        Save-File -Uri "$baseUrl/checksums.txt" -Path $Checksums
    }

    if (-not (Test-Path -LiteralPath $Archive -PathType Leaf)) {
        throw "archive not found: $Archive"
    }
    $archivePath = (Resolve-Path -LiteralPath $Archive).Path

    if (-not [string]::IsNullOrWhiteSpace($Checksums)) {
        if (-not (Test-Path -LiteralPath $Checksums -PathType Leaf)) {
            throw "checksum file not found: $Checksums"
        }
        $checksumsPath = (Resolve-Path -LiteralPath $Checksums).Path
        $archiveName = [System.IO.Path]::GetFileName($archivePath)
        $archiveChecksums = Read-Checksums -Path $checksumsPath
        if (-not $archiveChecksums.ContainsKey($archiveName)) {
            throw "checksum for $archiveName is missing"
        }
        $actual = Get-Sha256 -Path $archivePath
        if ($actual -ne $archiveChecksums[$archiveName]) {
            throw "checksum mismatch for $archiveName"
        }
    }

    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $required = @($BinaryName, "install.ps1", "checksums.txt")
    $zip = [System.IO.Compression.ZipFile]::OpenRead($archivePath)
    try {
        $seen = @{}
        foreach ($entry in $zip.Entries) {
            if ($required -notcontains $entry.FullName) {
                throw "unexpected file in archive: $($entry.FullName)"
            }
            if ($seen.ContainsKey($entry.FullName)) {
                throw "duplicate file in archive: $($entry.FullName)"
            }
            $seen[$entry.FullName] = $true
        }
        foreach ($name in $required) {
            if (-not $seen.ContainsKey($name)) {
                throw "archive is missing $name"
            }
        }
    } finally {
        $zip.Dispose()
    }

    $extractDir = Join-Path ([System.IO.Path]::GetTempPath()) ("llp-extract-" + [Guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory -Path $extractDir -Force | Out-Null
    try {
        Expand-Archive -LiteralPath $archivePath -DestinationPath $extractDir -Force
        $manifest = Read-Checksums -Path (Join-Path $extractDir "checksums.txt")
        foreach ($name in $manifest.Keys) {
            if ([System.IO.Path]::GetFileName($name) -ne $name) {
                throw "invalid file name in checksums.txt: $name"
            }
            $file = Join-Path $extractDir $name
            if (-not (Test-Path -LiteralPath $file -PathType Leaf)) {
                throw "archive is missing $name"
            }
            if ((Get-Sha256 -Path $file) -ne $manifest[$name]) {
                throw "checksum mismatch for $name"
            }
        }
        foreach ($name in @($BinaryName, "install.ps1")) {
            if (-not $manifest.ContainsKey($name)) {
                throw "checksum for $name is missing"
            }
        }

        if ([string]::IsNullOrWhiteSpace($env:LOCALAPPDATA)) {
            throw "LOCALAPPDATA is not set"
        }
        $installDir = Join-Path $env:LOCALAPPDATA "Programs\lightlaunchpad"
        New-Item -ItemType Directory -Path $installDir -Force | Out-Null
        $source = Join-Path $extractDir $BinaryName
        $target = Join-Path $installDir $BinaryName
        $staged = Join-Path $installDir "lightlaunchpad.new.exe"
        Copy-Item -LiteralPath $source -Destination $staged -Force
        try {
            Copy-Item -LiteralPath $staged -Destination $target -Force
        } catch {
            $old = "$target.old"
            if (Test-Path -LiteralPath $old) {
                Remove-Item -LiteralPath $old -Force -ErrorAction SilentlyContinue
            }
            try {
                if (Test-Path -LiteralPath $target) {
                    Move-Item -LiteralPath $target -Destination $old -Force
                }
                Move-Item -LiteralPath $staged -Destination $target -Force
            } catch {
                if (-not (Test-Path -LiteralPath $target) -and (Test-Path -LiteralPath $old)) {
                    Move-Item -LiteralPath $old -Destination $target -Force -ErrorAction SilentlyContinue
                }
                throw "could not replace ${target}: $($_.Exception.Message). Close LightLaunchpad and run the installer again."
            }
        }
        if (Test-Path -LiteralPath $staged) {
            Remove-Item -LiteralPath $staged -Force -ErrorAction SilentlyContinue
        }

        $pathAdded = Add-ToUserPath -Dir $installDir
        if ($pathAdded) {
            Send-EnvironmentChanged
        }
        Write-Host "Installed LightLaunchpad to $target"
        if ($pathAdded) {
            Write-Host "Added $installDir to the user PATH."
        }
        Write-Host "Open a new terminal and run: lightlaunchpad"
    } finally {
        if (Test-Path -LiteralPath $extractDir) {
            Remove-Item -LiteralPath $extractDir -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
} finally {
    if ($downloadDir -and (Test-Path -LiteralPath $downloadDir)) {
        Remove-Item -LiteralPath $downloadDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}
