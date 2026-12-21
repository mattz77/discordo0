# Builds the release zip: discordo.exe, the DLLs it needs and their licenses.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Ucrt64,
    [Parameter(Mandatory)][string]$LibDave,
    [string]$Exe = "discordo.exe",
    [string]$Output = "discordo-windows-x64.zip"
)

$ErrorActionPreference = "Stop"
$stage = Join-Path ([IO.Path]::GetTempPath()) "discordo-package"
if (Test-Path $stage) { Remove-Item $stage -Recurse -Force }
New-Item -ItemType Directory -Path "$stage\licenses" | Out-Null
Copy-Item $Exe, LICENSE, README.md $stage

# Walk the import tables; DLLs not found in these folders belong to Windows.
$search = @("$Ucrt64\bin", "$LibDave\bin")
$queue = [Collections.Generic.Queue[string]]::new()
$queue.Enqueue((Resolve-Path $Exe).Path)
$seen = @{}
while ($queue.Count) {
    foreach ($line in & "$Ucrt64\bin\objdump.exe" -p $queue.Dequeue()) {
        if ($line -notmatch 'DLL Name: (\S+)') { continue }
        $name = $Matches[1]
        if ($seen.ContainsKey($name)) { continue }
        $seen[$name] = $true
        $found = $search | ForEach-Object { Join-Path $_ $name } | Where-Object { Test-Path $_ } | Select-Object -First 1
        if ($found) {
            Copy-Item $found $stage
            $queue.Enqueue($found)
        }
    }
}
if (-not (Test-Path "$stage\libdave.dll")) { throw "libdave.dll was not collected" }

# A binary release has to carry every license; a missing one fails the build.
function Copy-License([string]$Name, [string]$Source) {
    if (-not (Test-Path $Source)) { throw "license for $Name not found: $Source" }
    New-Item -ItemType Directory -Path "$stage\licenses\$Name" -Force | Out-Null
    Copy-Item $Source "$stage\licenses\$Name" -Recurse
}

# MSYS2 DLL -> license file or folder under ucrt64\share.
$dllLicenses = @{
    "libogg-0.dll"      = "licenses\libogg\*"
    "libopus-0.dll"     = "licenses\opus\*"
    "libopusfile-0.dll" = "licenses\opusfile\*"
    "libportaudio.dll"  = "doc\portaudio\LICENSE.txt"
}
foreach ($dll in Get-ChildItem $stage -Filter *.dll) {
    if ($dll.Name -eq "libdave.dll") { continue }
    if (-not $dllLicenses.ContainsKey($dll.Name)) { throw "no license mapped for $($dll.Name)" }
    Copy-License $dll.BaseName "$Ucrt64\share\$($dllLicenses[$dll.Name])"
}
# Linked statically into the executable.
Copy-License "gcc" "$Ucrt64\share\licenses\gcc\*"
Copy-License "libwinpthread" "$Ucrt64\share\licenses\libwinpthread\*"

if (-not (Test-Path "$LibDave\licenses\libdave")) { throw "libdave licenses not found" }
Copy-Item "$LibDave\licenses\*" "$stage\licenses" -Recurse

Copy-License "go" "$(go env GOROOT)\LICENSE"
$modules = go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Dir}}{{end}}{{end}}' . | Sort-Object -Unique
if ($LASTEXITCODE -ne 0 -or -not $modules) { throw "go list failed" }
foreach ($module in $modules) {
    $path, $dir = $module -split '\|'
    $files = @(Get-ChildItem $dir -File | Where-Object Name -Match '^(LICEN[CS]E|COPYING|NOTICE|PATENTS)')
    if (-not ($files.Name -match '^(LICEN[CS]E|COPYING)')) { throw "license for Go module $path not found" }
    foreach ($file in $files) { Copy-License ($path -replace '/', '_') $file.FullName }
}

Compress-Archive -Path "$stage\*" -DestinationPath $Output -Force
$hash = (Get-FileHash $Output -Algorithm SHA256).Hash.ToLower()
"$hash  $(Split-Path $Output -Leaf)" | Set-Content "$Output.sha256" -Encoding ascii
Get-ChildItem $stage -Name
