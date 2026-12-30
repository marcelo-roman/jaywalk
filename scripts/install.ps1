# Installs Jaywalk on Windows. Run it again to update.
#
#   irm https://marceloroman.com.br/jaywalk/install.ps1 | iex
#
# Settings, as variables of the session:
#   $env:JAYWALK_VERSION   a version, such as 1.0.1. Default: the latest
#   $env:JAYWALK_ROLE      server or client. Installs without the wizard
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # the progress bar of Windows PowerShell makes the download slow
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $releases = if ($env:JAYWALK_RELEASES) { $env:JAYWALK_RELEASES } else { 'https://github.com/marcelo-roman/jaywalk/releases' }
    $role = $env:JAYWALK_ROLE
    if ($role -and $role -notin 'server', 'client') { throw "JAYWALK_ROLE is server or client, not $role" }

    # The variable of the session has the processor PowerShell was made for, which on ARM can be x64. This is the one of Windows.
    $processor = (Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager\Environment').PROCESSOR_ARCHITECTURE
    $arch = switch ($processor) { 'ARM64' { 'arm64' } 'AMD64' { 'x64' } default { throw "There is no version for the processor $processor" } }

    $version = $env:JAYWALK_VERSION -replace '^v'
    if (-not $version) {
        $request = [Net.WebRequest]::Create("$releases/latest")
        $request.AllowAutoRedirect = $false
        $answer = $request.GetResponse()
        $version = $answer.Headers['Location'] -replace '^.*/v'
        $answer.Close()
    }
    if ($version -notmatch '^\d+\.\d+\.\d+') { throw 'The latest version was not found' }

    $file = "Jaywalk-$version-$arch-setup.exe"
    $work = Join-Path ([IO.Path]::GetTempPath()) "jaywalk-$([guid]::NewGuid().ToString('N'))"
    New-Item $work -ItemType Directory | Out-Null
    try {
        Write-Host "Downloading Jaywalk $version for $arch"
        foreach ($download in @{ $file = $file; 'install-ps1.sha256' = 'sums' }.GetEnumerator()) {
            try { Invoke-WebRequest "$releases/download/v$version/$($download.Key)" -OutFile "$work\$($download.Value)" -UseBasicParsing }
            catch {
                if ($_.Exception.Response.StatusCode -eq 404) { throw "Version $version has no $($download.Key)" }
                throw
            }
        }
        $expected = Get-Content "$work\sums" | ForEach-Object { $hash, $name = $_ -split '\s+\*?', 2; if ($name -eq $file) { $hash } }
        if (-not $expected -or (Get-FileHash "$work\$file" -Algorithm SHA256).Hash -ne $expected) { throw 'The file is damaged: its hash is not the published one' }

        $start = @{ FilePath = "$work\$file"; PassThru = $true }
        if ($role) { $start.ArgumentList = '/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', "/ROLE=$role" }
        $setup = Start-Process @start
        $null = $setup.Handle # without it, Windows PowerShell does not keep the exit code
        $setup.WaitForExit() # -Wait would also wait for Jaywalk, which the wizard opens
        if ($setup.ExitCode -ne 0) { throw "The installer ended with the code $($setup.ExitCode)" }
        Write-Host "Jaywalk $version is installed"
        $program = "$env:LOCALAPPDATA\Programs\Jaywalk\jaywalk.exe"
        if ($role -and (Test-Path $program) -and -not (Get-Process jaywalk -ErrorAction SilentlyContinue)) { Start-Process $program }
    }
    finally {
        # Windows holds the installer for a moment after it ends.
        for ($i = 0; $i -lt 20 -and (Test-Path $work); $i++) {
            if ($i) { Start-Sleep -Milliseconds 250 }
            Remove-Item $work -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
}
