# Replaces the Jaywalk of this user with a build made on another machine, and opens it. For tests: the Makefile calls it.
#   Keep   leaves the settings as they are
#   New    keeps the settings in another folder, and Jaywalk opens as on a new machine
#   Back   returns the settings that New kept. Does not change the program
param([string]$From = '.', [ValidateSet('Keep', 'New', 'Back')][string]$Settings = 'Keep')
$ErrorActionPreference = 'Stop'
$folder = "$env:LOCALAPPDATA\Programs\Jaywalk"
$program = "$folder\jaywalk.exe"
$current = "$env:APPDATA\jaywalk"
$saved = "$env:APPDATA\jaywalk-saved"
if ($Settings -eq 'Back' -and -not (Test-Path $saved)) { throw "There are no settings to return in $saved" }
New-Item $folder -ItemType Directory -Force | Out-Null

$open = Get-Process jaywalk -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $program }
if ($open) { $open | Stop-Process -Force; $open | Wait-Process -Timeout 10 }

# The settings of a test never replace the ones that were saved first, and nothing is deleted.
$test = "$env:APPDATA\jaywalk-test-$(Get-Date -Format yyyyMMdd-HHmmss)"
if ($Settings -eq 'New' -and (Test-Path $current)) { Move-Item $current $(if (Test-Path $saved) { $test } else { $saved }) }
if ($Settings -eq 'Back') {
    if (Test-Path $current) { Move-Item $current $test }
    Move-Item $saved $current
}

if ($Settings -ne 'Back') {
    foreach ($name in 'jaywalk.exe', 'jaywalk-input.exe') {
        Get-ChildItem $folder -Filter "$name.*.old" | Remove-Item -Force -ErrorAction SilentlyContinue
        # Windows lets a program that is still running change its name, but not be written over.
        if (Test-Path "$folder\$name") { Move-Item "$folder\$name" "$folder\$name.$([guid]::NewGuid().ToString('N')).old" }
        Copy-Item "$From\$name" "$folder\$name"
        Unblock-File "$folder\$name"
    }
    Get-ChildItem $folder -Filter '*.old' | Remove-Item -Force -ErrorAction SilentlyContinue
}

if ($env:SSH_CONNECTION) {
    # A program opened by SSH does not appear on the screen. A task opens it on the desktop of the user.
    Remove-Item "$From\jaywalk.exe", "$From\jaywalk-input.exe" -Force -ErrorAction SilentlyContinue
    $task = 'jaywalk-dev-install'
    $user = [Security.Principal.WindowsIdentity]::GetCurrent().Name
    Register-ScheduledTask $task -Force -Action (New-ScheduledTaskAction -Execute $program) `
        -Principal (New-ScheduledTaskPrincipal -UserId $user -LogonType Interactive -RunLevel Limited) `
        -Settings (New-ScheduledTaskSettingsSet -ExecutionTimeLimit 0 -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries) | Out-Null
    Start-ScheduledTask $task
}
else { Start-Process $program }

for ($i = 0; $i -lt 40; $i++) {
    if (Get-Process jaywalk -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $program }) { break }
    Start-Sleep -Milliseconds 250
}
if ($env:SSH_CONNECTION) { Unregister-ScheduledTask $task -Confirm:$false }
if ($i -eq 40) { throw "Jaywalk is in $folder, but it did not open. Is $env:USERNAME signed in to Windows?" }
"Jaywalk is open on $env:COMPUTERNAME. Settings: $(@{ Keep = 'not changed'; New = "new. The others are in $saved"; Back = 'returned' }[$Settings])"
