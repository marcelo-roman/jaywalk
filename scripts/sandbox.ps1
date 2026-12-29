# Opens Windows Sandbox with the x64 build: by default with the installer ready to click, with -Test running test-installer.ps1.
# Enable it once, as administrator: Enable-WindowsOptionalFeature -Online -All -FeatureName Containers-DisposableClientVM
param([Parameter(Mandatory)][string]$Version, [switch]$Test)
$ErrorActionPreference = 'Stop'
Set-Location "$PSScriptRoot/.."
if (-not (Test-Path "$env:SystemRoot/System32/WindowsSandbox.exe")) { throw 'Windows Sandbox is off. The command to enable it is at the top of this file.' }

# The sandbox cannot see folders of WSL, so it gets a copy.
$shared = "$env:TEMP\pointerdeck-sandbox"
New-Item "$shared\dist", "$shared\scripts" -ItemType Directory -Force | Out-Null
Copy-Item "dist/Pointerdeck-$Version-x64-setup.exe" "$shared\dist"
Copy-Item scripts/test-installer.ps1 "$shared\scripts"

$command = 'explorer.exe C:\pointerdeck\dist'
if ($Test) { $command = "cmd.exe /c start powershell.exe -NoExit -ExecutionPolicy Bypass -File C:\pointerdeck\scripts\test-installer.ps1 -Version $Version" }
Set-Content "$shared\pointerdeck.wsb" @"
<Configuration>
  <MappedFolders>
    <MappedFolder>
      <HostFolder>$shared</HostFolder>
      <SandboxFolder>C:\pointerdeck</SandboxFolder>
      <ReadOnly>true</ReadOnly>
    </MappedFolder>
  </MappedFolders>
  <LogonCommand>
    <Command>$command</Command>
  </LogonCommand>
</Configuration>
"@
Start-Process "$shared\pointerdeck.wsb"
