# Builds the installer and the portable zip into dist. Needs Windows, Go and Inno Setup 6.
param([Parameter(Mandatory)][string]$Version, [ValidateSet('x64', 'arm64')][string]$Arch = 'x64')
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Set-Location "$PSScriptRoot/.."

$goarch = @{ x64 = 'amd64'; arm64 = 'arm64' }[$Arch]
$fileVersion = ($Version -replace '[-+].*') + '.0'
$iscc = "${env:ProgramFiles(x86)}/Inno Setup 6/ISCC.exe", "$env:LOCALAPPDATA/Programs/Inno Setup 6/ISCC.exe" | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $iscc) { throw 'Inno Setup 6 is not installed' }

$publish = "publish/$Arch"
if (Test-Path $publish) { Remove-Item $publish -Recurse -Force }
New-Item dist, "$publish/licenses" -ItemType Directory -Force | Out-Null

# Runs on this machine, so it comes before GOARCH changes.
go run github.com/tc-hib/go-winres@v0.3.3 simply --arch $goarch --out cmd/pointerdeck/rsrc --icon installer/pointerdeck.ico --manifest gui `
    --product-name Pointerdeck --file-description Pointerdeck --original-filename pointerdeck.exe --copyright 'Marcelo Roman, MIT license' `
    --product-version $Version --file-version $fileVersion

$env:GOOS = 'windows'; $env:GOARCH = $goarch; $env:CGO_ENABLED = '0'
try {
    go build -trimpath -ldflags "-s -w -H=windowsgui -X main.stamped=v$Version" -o "$publish/pointerdeck.exe" ./cmd/pointerdeck
    $modules = go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Dir}}{{end}}{{end}}' ./cmd/pointerdeck | Sort-Object -Unique
}
finally { Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED }

Copy-Item LICENSE, pointerdeck.example.yaml $publish
Copy-Item "$(go env GOROOT)/LICENSE" "$publish/licenses/go.txt"
foreach ($module in $modules | Where-Object { $_ }) {
    $path, $folder = $module -split '\|'
    Copy-Item "$folder/LICENSE" "$publish/licenses/$($path -replace '/', '-').txt"
}

Compress-Archive "$publish/*" "dist/Pointerdeck-$Version-$Arch-portable.zip" -Force
& $iscc /Qp "/DAppVersion=$Version" "/DFileVersion=$fileVersion" "/DArch=$Arch" "/DSource=$((Resolve-Path $publish).Path)" "/O$((Resolve-Path dist).Path)" installer/pointerdeck.iss
Get-ChildItem dist | ForEach-Object { '{0}  {1:N1} MB' -f $_.Name, ($_.Length / 1MB) }
