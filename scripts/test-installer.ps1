# Installs the x64 build in silence in each role, opens it, updates it, and uninstalls it. Only for a clean machine, such as Windows Sandbox.
param([Parameter(Mandatory)][string]$Version)
$ErrorActionPreference = 'Stop'
Set-Location "$PSScriptRoot/.."
$setup = (Resolve-Path "dist/Jaywalk-$Version-x64-setup.exe").Path
$folder = "$env:LOCALAPPDATA\Programs\Jaywalk"
$settings = "$env:APPDATA\jaywalk"
$flit = "$env:APPDATA\flit"
$run = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$menu = "$env:APPDATA\Microsoft\Windows\Start Menu\Programs"
foreach ($path in $folder, $settings, $flit) { if (Test-Path $path) { throw "$path already exists: this test needs a clean machine" } }

function Assert([bool]$Ok, [string]$What) { if (-not $Ok) { throw "FAILED: $What" }; "ok  $What" }

function Invoke-Setup([string]$Path, [string[]]$Options = @()) {
    $process = Start-Process $Path -ArgumentList (@('/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART') + $Options) -PassThru
    if (-not $process.WaitForExit(90000)) { throw "$Path did not finish" }
    $process.ExitCode
}

function Get-Autostart([string]$Name) { (Get-ItemProperty $run).$Name }

function Test-Rule { netsh advfirewall firewall show rule name='Jaywalk on the local network' | Out-Null; $LASTEXITCODE -eq 0 }

function Test-Helper { Test-Path "$env:ProgramFiles\Jaywalk\jaywalk-input.exe" }

function Uninstall {
    Assert ((Invoke-Setup "$folder\unins000.exe") -eq 0) 'uninstalls'
    # The uninstaller removes itself last, after it returns. Installing before that would leave two of them.
    for ($i = 0; $i -lt 40 -and (Test-Path $folder); $i++) { Start-Sleep -Milliseconds 500 }
    Assert (-not (Test-Path $folder)) 'the program is gone'
    Assert (-not (Get-Autostart jaywalk)) 'it no longer starts with Windows'
    Assert (-not (Test-Rule)) 'the firewall rule is gone'
    Assert (-not (Test-Helper)) 'the helper is gone'
    Assert (Test-Path "$settings\secret") 'the settings stay'
    Remove-Item $settings -Recurse
}

'== server'
Assert ((Invoke-Setup $setup '/ROLE=server') -eq 0) 'installs'
$info = (Get-Item "$folder\jaywalk.exe").VersionInfo
Assert ($info.ProductName -eq 'Jaywalk' -and $info.ProductVersion.StartsWith($Version)) "the program says it is $Version"
Assert (Test-Path "$menu\Jaywalk.lnk") 'there is a shortcut in the Start menu'
Assert ((Get-Autostart jaywalk) -like '*-background') 'it starts with Windows'
Assert (Test-Rule) 'the firewall allows it'
Assert (Test-Path "$folder\jaywalk-input.exe") 'has the helper for administrator windows'
Assert (-not (Test-Helper)) 'in silence, it does not put the helper in Program Files'
foreach ($file in 'LICENSE', 'licenses\go.txt', 'licenses\golang.org-x-sys.txt', 'licenses\gopkg.in-yaml.v3.txt') { Assert (Test-Path "$folder\$file") "has $file" }
$secret = (Get-Content "$settings\secret" -Raw).Trim()
Assert ($secret.Length -eq 43) 'a secret of 256 bits was created'

$app = Start-Process "$folder\jaywalk.exe" -PassThru
$port = $null
for ($i = 0; $i -lt 30 -and -not $port; $i++) { Start-Sleep -Milliseconds 500; $port = Get-NetTCPConnection -LocalPort 24801 -State Listen -ErrorAction SilentlyContinue }
if (-not $port) { Get-Content "$settings\*.log" -ErrorAction SilentlyContinue }
Assert ([bool]$port -and -not $app.HasExited) 'it opens and waits for the other machines'

Assert ((Invoke-Setup $setup) -eq 0) 'updates while it is open'
Assert ($app.HasExited) 'the update closed the program'
for ($i = 0; $i -lt 20 -and -not (Get-Process jaywalk -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Milliseconds 500 }
Assert ([bool](Get-Process jaywalk -ErrorAction SilentlyContinue)) 'and opened it again'
Assert ((Get-Content "$settings\secret" -Raw).Trim() -eq $secret) 'the update kept the secret'
Uninstall

'== client'
Assert ((Invoke-Setup $setup '/ROLE=client', '/TASKS=firewall') -eq 0) 'installs'
Assert ((Get-Content "$settings\jaywalk.yaml" -Raw) -match 'connect: "auto"') 'looks for the server on its own'
Assert (-not (Test-Path "$settings\secret")) 'needs no secret'
$app = Start-Process "$folder\jaywalk.exe" -PassThru
$waiting = $false
for ($i = 0; $i -lt 30 -and -not $waiting; $i++) { Start-Sleep -Milliseconds 500; $waiting = [bool](Get-Content "$settings\*.log" -ErrorAction SilentlyContinue | Select-String 'waiting to be added') }
Assert ($waiting -and -not $app.HasExited) 'it opens and waits to be added'
Assert ((Invoke-Setup $setup) -eq 0) 'updates while it is open'
Assert (-not (Test-Path "$settings\secret")) 'the update invents no secret'
Set-Content "$settings\secret" $secret
Uninstall

'== client by hand'
$given = Join-Path $env:TEMP 'jaywalk-secret'
Set-Content $given $secret
Assert ((Invoke-Setup $setup '/ROLE=client', "/SECRETFILE=`"$given`"", '/CONNECT=192.168.0.10', '/TASKS=firewall') -eq 0) 'installs'
Remove-Item $given
Assert ((Get-Content "$settings\secret" -Raw).Trim() -eq $secret) 'has the secret of the server'
Assert ((Get-Content "$settings\jaywalk.yaml" -Raw) -match 'connect: "192\.168\.0\.10"') 'has the address of the server'
Assert (-not (Get-Autostart jaywalk)) 'respects the choice of not starting with Windows'
Uninstall

if ((Get-AuthenticodeSignature $setup).Status -eq 'Valid') {
    '== with administrator windows'
    Assert ((Invoke-Setup $setup '/ROLE=client', '/ADMINISTRATOR=1') -eq 0) 'installs'
    Assert (Test-Helper) 'the helper is in Program Files'
    Assert ((Invoke-Setup $setup) -eq 0) 'updates'
    Assert (Test-Helper) 'the update keeps the helper'
    Set-Content "$settings\secret" $secret
    Uninstall
}

'== from flit, the former name'
New-Item $flit -ItemType Directory | Out-Null
Set-Content "$flit\flit.yaml" "client:`n  connect: auto"
Set-Content "$flit\secret" $secret
Set-Content "$menu\flit.lnk" ''
Set-ItemProperty $run flit 'flit.exe'
Assert ((Invoke-Setup $setup) -eq 0) 'installs'
Assert ((Get-Content "$settings\jaywalk.yaml" -Raw) -match 'connect: auto') 'copied the settings'
Assert ((Get-Content "$settings\secret" -Raw).Trim() -eq $secret) 'copied the secret'
Assert (-not (Get-Autostart flit) -and -not (Test-Path "$menu\flit.lnk")) 'the old one no longer starts'
Assert (Test-Path "$flit\flit.yaml") 'left the old folder alone'
Uninstall
Remove-Item $flit -Recurse

"Jaywalk $Version passed."
# GitHub ends the step with the code of the last netsh, which is 1 when the rule is gone.
$global:LASTEXITCODE = 0
