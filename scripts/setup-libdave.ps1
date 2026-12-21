# Downloads the official libdave build for Windows x64, checks its SHA256 and
# writes dave.pc so that cgo can find it through pkg-config.
[CmdletBinding()]
param([string]$Destination = (Join-Path $env:LOCALAPPDATA "libdave-1.1.0"))

$ErrorActionPreference = "Stop"
$version = "1.1.0"
$url = "https://github.com/discord/libdave/releases/download/v$version%2Fcpp/libdave-Windows-X64-boringssl.zip"
$sha256 = "fe54cffcfd948e75b49b0858def30ff1de069803c23fcf19893a069dc3248697"

$zip = Join-Path ([IO.Path]::GetTempPath()) "libdave-$version.zip"
Invoke-WebRequest -Uri $url -OutFile $zip -UseBasicParsing
$actual = (Get-FileHash $zip -Algorithm SHA256).Hash
if ($actual -ne $sha256) { throw "libdave checksum mismatch: $actual" }
Expand-Archive -Path $zip -DestinationPath $Destination -Force
Remove-Item $zip

$prefix = (Resolve-Path $Destination).Path.Replace('\', '/')
New-Item -ItemType Directory -Force -Path "$Destination\pkgconfig" | Out-Null
@"
Name: dave
Description: Discord libdave prebuilt
Version: $version
Cflags: -I"$prefix/include/dave"
Libs: -L"$prefix/bin" -ldave
"@ | Set-Content -Path "$Destination\pkgconfig\dave.pc" -Encoding ascii

Write-Host "libdave $version installed in $Destination"
Write-Host "Add to PKG_CONFIG_PATH: $Destination\pkgconfig"
Write-Host "Add to PATH:            $Destination\bin"
