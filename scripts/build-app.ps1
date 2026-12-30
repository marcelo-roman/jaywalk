# Builds jaywalk.exe for Windows into a folder. Needs Windows and Go. The key of the statistics comes from the environment variable STATISTICS_KEY.
param([Parameter(Mandatory)][string]$Version, [Parameter(Mandatory)][ValidateSet('x64', 'arm64')][string]$Arch, [Parameter(Mandatory)][string]$Output)
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Set-Location "$PSScriptRoot/.."

$goarch = @{ x64 = 'amd64'; arm64 = 'arm64' }[$Arch]
if (Test-Path $Output) { Remove-Item $Output -Recurse -Force }
New-Item "$Output/licenses" -ItemType Directory -Force | Out-Null

# Runs on this machine, so it comes before GOARCH changes.
go run github.com/tc-hib/go-winres@v0.3.3 simply --arch $goarch --out cmd/jaywalk/rsrc --icon installer/jaywalk.ico --manifest gui `
    --product-name Jaywalk --file-description Jaywalk --original-filename jaywalk.exe --copyright 'Marcelo Roman, MIT license' `
    --product-version $Version --file-version "$($Version -replace '[-+].*').0"

$env:GOOS = 'windows'; $env:GOARCH = $goarch; $env:CGO_ENABLED = '0'
try {
    go build -trimpath -ldflags "-s -w -H=windowsgui -X main.stamped=v$Version -X main.statisticsKey=$env:STATISTICS_KEY" -o "$Output/jaywalk.exe" ./cmd/jaywalk
    $modules = go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Dir}}{{end}}{{end}}' ./cmd/jaywalk | Sort-Object -Unique
}
finally { Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED }

Copy-Item LICENSE $Output
Copy-Item "$(go env GOROOT)/LICENSE" "$Output/licenses/go.txt"
foreach ($module in $modules | Where-Object { $_ }) {
    $path, $folder = $module -split '\|'
    Copy-Item "$folder/LICENSE" "$Output/licenses/$($path -replace '/', '-').txt"
}
