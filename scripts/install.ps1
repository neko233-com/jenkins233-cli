$ErrorActionPreference = "Stop"

$BinaryName = "jenkins233"
$Repo = "neko233-com/jenkins233-cli"

$installDir = Join-Path $env:LOCALAPPDATA $BinaryName
if (!(Test-Path $installDir)) {
    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
}

$url = "https://github.com/$Repo/releases/latest/download/${BinaryName}_windows_amd64"
$dest = Join-Path $installDir "$BinaryName.exe"

Write-Host "Installing $BinaryName..."

try {
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
    Invoke-WebRequest -Uri $url -OutFile $dest -UseBasicParsing
} catch {
    Write-Error "Failed to download: $_"
    exit 1
}

$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$installDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$installDir", "User")
    $env:Path = "$env:Path;$installDir"
    Write-Host "Added $installDir to PATH."
}

Write-Host "Installed $BinaryName to $dest"
Write-Host "Run '$BinaryName --help' to get started."