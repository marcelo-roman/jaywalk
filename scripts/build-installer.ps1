# Builds the installer and the portable zip into dist. Needs Windows, Go and Inno Setup 6.
#
# The certificate is not here: an outside service signs the files. So a signed build has steps, and the files are signed between them:
#   Publish   builds the program, and leaves in signing/<arch>/app what must be signed: the programs and the uninstaller
#   Package   takes the signed files back and builds the zip and the installer, which must be signed too
#   Verify    fails if anything is not signed
param(
    [Parameter(Mandatory)][string]$Version,
    [ValidateSet('x64', 'arm64')][string]$Arch = 'x64',
    [ValidateSet('All', 'Publish', 'Package', 'Verify')][string]$Step = 'All',
    [switch]$Signed
)
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Set-Location "$PSScriptRoot/.."

$publish = "publish/$Arch"
$uninstaller = "signing/$Arch/uninstaller"
$toSign = "signing/$Arch/app"
$policy = "publish/policy-$Arch"
$setup = "dist/Jaywalk-$Version-$Arch-setup.exe"
$zip = "dist/Jaywalk-$Version-$Arch-portable.zip"
if ($Signed -and $Version.Length -ne 5) { throw "installer/signpath is written for a version of 5 characters, and $Version is not. See the comment in those files." }

function Reset-Folder([string]$Path) {
    if (Test-Path $Path) { Remove-Item $Path -Recurse -Force }
    New-Item $Path -ItemType Directory -Force | Out-Null
}

# The installer shows docs/privacy.md, so it needs the text without the marks of Markdown.
function Export-Policy {
    Reset-Folder $policy
    foreach ($language in @{ en = 'docs/privacy.md'; ptbr = 'docs/privacy.pt-BR.md'; es = 'docs/privacy.es.md' }.GetEnumerator()) {
        $text = (Get-Content $language.Value -Encoding utf8 | Where-Object { $_ -notmatch '^\| ---|privacy(\.pt-BR|\.es)?\.md\)' }) -join "`n"
        $text = $text -replace '\[([^\]]+)\]\((https:[^)]+)\)', '$1 ($2)' -replace '\[([^\]]+)\]\([^)]+\)', '$1'
        $text -replace '\*\*|`' -replace '(?m)^#+ ' -replace '(?m)^\| |( \|)+$' -replace ' \| ', ' - ' -replace "\n{3,}", "`n`n" |
            Set-Content "$policy/$($language.Key).txt" -Encoding utf8BOM
    }
}

function Invoke-Compiler {
    $compiler = "${env:ProgramFiles(x86)}/Inno Setup 6/ISCC.exe", "$env:LOCALAPPDATA/Programs/Inno Setup 6/ISCC.exe" | Where-Object { Test-Path $_ } | Select-Object -First 1
    if (-not $compiler) { throw 'Inno Setup 6 is not installed' }
    $options = "/DAppVersion=$Version", "/DFileVersion=$($Version -replace '[-+].*').0", "/DArch=$Arch", "/DSource=$((Resolve-Path $publish).Path)", "/O$((Resolve-Path dist).Path)"
    if ($Signed) { $options += "/DSignedUninstallerDir=$((Resolve-Path $uninstaller).Path)" }
    if ($env:STATISTICS_KEY) { Export-Policy; $options += "/DPrivacy=$((Resolve-Path $policy).Path)" }
    & $compiler /Qp @options installer/jaywalk.iss
}

# Inno Setup writes the uninstaller, stops, and only goes on when it finds the same file signed.
function Export-Uninstaller {
    Reset-Folder $uninstaller
    $PSNativeCommandUseErrorActionPreference = $false
    Invoke-Compiler
    $file = Get-ChildItem $uninstaller -Filter *.e32
    if (-not $file) { throw 'Inno Setup did not leave the uninstaller to be signed' }
    Copy-Item $file "$toSign/uninstaller.exe"
}

function Publish-App {
    & "$PSScriptRoot/build-app.ps1" -Version $Version -Arch $Arch -Output $publish -Signed:$Signed
    Copy-Item jaywalk.example.yaml $publish
}

function Restore-SignedFiles {
    Copy-Item "$toSign/uninstaller.exe" (Get-ChildItem $uninstaller -Filter *.e32)
    Copy-Item "$toSign/jaywalk.exe", "$toSign/jaywalk-input.exe" $publish -Force
}

function Build-Package {
    Compress-Archive "$publish/*" $zip -Force
    Invoke-Compiler
    Get-ChildItem dist | ForEach-Object { '{0}  {1:N1} MB' -f $_.Name, ($_.Length / 1MB) }
}

function Assert-Signed {
    $files = Get-Item $setup, "$toSign/uninstaller.exe", "$publish/jaywalk.exe", "$publish/jaywalk-input.exe"
    foreach ($file in $files) {
        $signature = Get-AuthenticodeSignature $file
        if ($signature.Status -ne 'Valid') { throw "$($file.Name): $($signature.Status). $($signature.StatusMessage)" }
    }
    "$($files.Count) files signed by $((Get-AuthenticodeSignature $setup).SignerCertificate.Subject)"
}

New-Item dist -ItemType Directory -Force | Out-Null
if ($Step -in 'All', 'Publish') { Publish-App }
if ($Step -eq 'Publish' -and $Signed) { Reset-Folder $toSign; Copy-Item "$publish/jaywalk.exe", "$publish/jaywalk-input.exe" $toSign; Export-Uninstaller }
if ($Step -eq 'Package' -and $Signed) { Restore-SignedFiles }
if ($Step -in 'All', 'Package') { Build-Package }
if ($Step -eq 'Verify') { Assert-Signed }
