# Builds the package of the Microsoft Store for x64 and ARM64 into dist. Needs Windows, Go and winapp (winget install Microsoft.winappcli --source winget).
#
# The Store signs the package, so it leaves here unsigned. Windows only installs an unsigned package from its folder, with Developer Mode on:
#   Add-AppxPackage -Register publish/msix/x64/AppxManifest.xml
param([Parameter(Mandatory)][ValidatePattern('^\d+\.\d+\.\d+$')][string]$Version, [ValidateSet('x64', 'arm64')][string[]]$Arch = @('x64', 'arm64'))
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$env:WINAPP_CLI_TELEMETRY_OPTOUT = '1'
Set-Location "$PSScriptRoot/.."
$source = 'installer/msix'

function Export-Manifest([string]$Architecture, [string]$Folder) {
    $manifest = [xml]::new()
    $manifest.PreserveWhitespace = $true
    $manifest.Load("$PWD/$source/AppxManifest.xml")
    $manifest.Package.Identity.Version = "$Version.0" # the Store keeps the fourth part for itself
    $manifest.Package.Identity.ProcessorArchitecture = $Architecture
    $manifest.Save("$PWD/$Folder/AppxManifest.xml")
}

# The index of the texts and of the sizes of the icons. The strings themselves go inside it.
function Export-Resources([string]$Folder) {
    Copy-Item "$source/Assets" $Folder -Recurse
    Copy-Item "$source/Strings" $Folder -Recurse
    $settings = "$Folder/priconfig.xml"
    winapp tool --quiet makepri createconfig /cf $settings /dq en_pt-BR_es /pv 10.0.0 /o | Out-Null
    # Without this, makepri would split the index in files that only a bundle of resources reads.
    $config = [xml](Get-Content $settings)
    $packaging = $config.resources.SelectSingleNode('packaging')
    if ($packaging) { [void]$config.resources.RemoveChild($packaging); $config.Save("$PWD/$settings") }
    winapp tool --quiet makepri new /pr $Folder /cf $settings /mn "$Folder/AppxManifest.xml" /of "$Folder/resources.pri" /o | Out-Null
    Remove-Item $settings, "$Folder/Strings" -Recurse
}

New-Item dist -ItemType Directory -Force | Out-Null
$folders = @(foreach ($architecture in $Arch) {
    $folder = "publish/msix/$architecture"
    & "$PSScriptRoot/build-app.ps1" -Version $Version -Arch $architecture -Output $folder | Out-Host
    Export-Manifest $architecture $folder
    Export-Resources $folder
    $folder
})

$output = "dist/Jaywalk-$Version-store.$(if ($Arch.Count -gt 1) { 'msixbundle' } else { 'msix' })"
if (Test-Path $output) { Remove-Item $output }
winapp package @folders --no-sign --skip-pri --output $output
Get-Item $output | ForEach-Object { '{0}  {1:N1} MB' -f $_.Name, ($_.Length / 1MB) }
