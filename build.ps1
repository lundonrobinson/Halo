# Builds Halo and packs the release zip into dist.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

if ((Get-Content cmd/halo/main_windows.go -Raw) -notmatch 'const version = "([\d.]+)"') { throw 'Version not found' }
$version = $Matches[1]
$name = "Halo-$version-windows-x64"
if (Test-Path dist) { Remove-Item dist -Recurse -Force }
$folder = New-Item -ItemType Directory "dist/$name"

$env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
go build -trimpath -ldflags '-s -w -H windowsgui' -o "$folder/Halo.exe" ./cmd/halo
if ($LASTEXITCODE) { throw 'Halo.exe did not build' }
go build -trimpath -ldflags '-s -w' -o "$folder/halo-bridge.exe" ./cmd/halo-bridge
if ($LASTEXITCODE) { throw 'halo-bridge.exe did not build' }

Copy-Item docs/START-HERE.txt, LICENSE $folder
Copy-Item LICENSES $folder -Recurse
Compress-Archive -Path $folder -DestinationPath "dist/$name.zip"
$hash = (Get-FileHash "dist/$name.zip" -Algorithm SHA256).Hash.ToLower()
[IO.File]::WriteAllText("$PSScriptRoot/dist/SHA256SUMS.txt", "$hash  $name.zip`n")
Write-Output "Built dist/$name.zip"
