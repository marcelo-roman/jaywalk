# Installs with install.ps1 the x64 installer that build-installer.ps1 left in dist, and uninstalls it. Only for a clean machine.
param([Parameter(Mandatory)][string]$Version)
$ErrorActionPreference = 'Stop'
Set-Location "$PSScriptRoot/.."
$folder = "$env:LOCALAPPDATA\Programs\Jaywalk"
$settings = "$env:APPDATA\jaywalk"
foreach ($path in $folder, $settings) { if (Test-Path $path) { throw "$path already exists: this test needs a clean machine" } }

function Assert([bool]$Ok, [string]$What) { if (-not $Ok) { throw "FAILED: $What" }; "ok  $What" }

$site = Join-Path ([IO.Path]::GetTempPath()) 'jaywalk-site'
$published = "$site\download\v$Version"
$setup = "Jaywalk-$Version-x64-setup.exe"
New-Item $published -ItemType Directory -Force | Out-Null
Copy-Item "dist\$setup" $published
Copy-Item scripts\install.ps1 $site
"$((Get-FileHash "$published\$setup" -Algorithm SHA256).Hash.ToLower())  $setup" | Set-Content "$published\install-ps1.sha256"
$server = Start-Process python -ArgumentList '-m', 'http.server', '8765', '--bind', '127.0.0.1', '--directory', "`"$site`"" -PassThru
try {
    $env:JAYWALK_RELEASES = 'http://127.0.0.1:8765'
    $env:JAYWALK_VERSION = $Version
    $env:JAYWALK_ROLE = 'client'
    for ($i = 0; $i -lt 40; $i++) { try { Invoke-WebRequest "$env:JAYWALK_RELEASES/install.ps1" -UseBasicParsing | Out-Null; break } catch { Start-Sleep -Milliseconds 250 } }

    # The same way a person runs it.
    Invoke-RestMethod "$env:JAYWALK_RELEASES/install.ps1" | Invoke-Expression
    Assert (Test-Path "$folder\jaywalk.exe") 'installs'
    Assert ([bool](Get-Process jaywalk -ErrorAction SilentlyContinue)) 'opens Jaywalk'
    Assert ((Get-Content "$settings\jaywalk.yaml" -Raw) -match '(?m)^client:') 'uses the role'

    Stop-Process -Name jaywalk -Force
    (Start-Process "$folder\unins000.exe" -ArgumentList '/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART' -PassThru).WaitForExit()
    for ($i = 0; $i -lt 40 -and (Test-Path $folder); $i++) { Start-Sleep -Milliseconds 500 }
    Remove-Item $settings -Recurse

    Add-Content "$published\$setup" 'changed'
    $problem = try { Invoke-RestMethod "$env:JAYWALK_RELEASES/install.ps1" | Invoke-Expression } catch { "$_" }
    Assert ("$problem" -match 'its hash is not the published one' -and -not (Test-Path $folder)) 'refuses a changed file'
}
finally {
    Stop-Process $server
    Remove-Item $site -Recurse -Force -ErrorAction SilentlyContinue
}
