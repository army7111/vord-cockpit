# Vord Cockpit: toglie la parte di sistema (lanciato dal disinstallatore, già amministratore).
# Ferma l'agent con calma (all'uscita rimette le opzioni di DCS), poi attività, firewall, monitor virtuale e driver.
param([Parameter(Mandatory)][string]$Dir)
$ErrorActionPreference = 'Continue'
$hw = 'Root\MttVDD'
$classe = '{4D36E968-E325-11CE-BFC1-08002BE10318}'

$t = Get-ScheduledTask -TaskName 'Vord Cockpit' -ErrorAction SilentlyContinue
if ($t -and $t.State -eq 'Running') { Stop-ScheduledTask -TaskName 'Vord Cockpit'; Start-Sleep 5 }
Get-Process VordCockpit, vord-video -ErrorAction SilentlyContinue | Stop-Process -Force
if ($t) { Unregister-ScheduledTask -TaskName 'Vord Cockpit' -Confirm:$false }

Get-NetFirewallRule -Group 'Vord Cockpit' -ErrorAction SilentlyContinue | Remove-NetFirewallRule

$d = Get-PnpDevice -Class Display -ErrorAction SilentlyContinue | Where-Object { $_.HardwareID -contains $hw }
if ($d) {
    $d | Disable-PnpDevice -Confirm:$false -ErrorAction SilentlyContinue
    & (Join-Path $Dir 'driver\nefconc.exe') --remove-device-node --hardware-id $hw --class-guid $classe | Out-Null
}
Get-WindowsDriver -Online -ErrorAction SilentlyContinue | Where-Object { $_.OriginalFileName -like '*\mttvdd.inf' } |
    ForEach-Object { pnputil /delete-driver $_.Driver /uninstall /force | Out-Null }
Remove-Item -Recurse -Force 'C:\VirtualDisplayDriver' -ErrorAction SilentlyContinue
exit 0
