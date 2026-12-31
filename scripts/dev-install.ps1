# Replaces the Jaywalk of this user with a build made on another machine, and opens it. For tests: "make install-windows" and "make install-remote" call it.
param([string]$From = '.')
$ErrorActionPreference = 'Stop'
$folder = "$env:LOCALAPPDATA\Programs\Jaywalk"
$program = "$folder\jaywalk.exe"
New-Item $folder -ItemType Directory -Force | Out-Null

Get-Process jaywalk -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $program } | Stop-Process -Force
foreach ($name in 'jaywalk.exe', 'jaywalk-input.exe') {
    Get-ChildItem $folder -Filter "$name.*.old" | Remove-Item -Force -ErrorAction SilentlyContinue
    # Windows lets a program that is still running change its name, but not be written over.
    if (Test-Path "$folder\$name") { Move-Item "$folder\$name" "$folder\$name.$([guid]::NewGuid().ToString('N')).old" }
    Copy-Item "$From\$name" "$folder\$name"
    Unblock-File "$folder\$name"
}
Get-ChildItem $folder -Filter '*.old' | Remove-Item -Force -ErrorAction SilentlyContinue

if ($env:SSH_CONNECTION) {
    # A program opened by SSH does not appear on the screen. A task opens it on the desktop of the user.
    Remove-Item "$From\jaywalk.exe", "$From\jaywalk-input.exe" -Force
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
"Installed and open on $env:COMPUTERNAME"
