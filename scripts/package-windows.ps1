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

foreach ($name in "gcc-libs", "libwinpthread", "libogg", "opus", "opusfile", "portaudio") {
    if (Test-Path "$Ucrt64\share\licenses\$name") {
        Copy-Item "$Ucrt64\share\licenses\$name" "$stage\licenses\$name" -Recurse
    }
}
Copy-Item "$LibDave\licenses\*" "$stage\licenses"

Compress-Archive -Path "$stage\*" -DestinationPath $Output -Force
$hash = (Get-FileHash $Output -Algorithm SHA256).Hash.ToLower()
"$hash  $(Split-Path $Output -Leaf)" | Set-Content "$Output.sha256" -Encoding ascii
Get-ChildItem $stage -Name
