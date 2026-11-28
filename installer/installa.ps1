# Vord Cockpit: parte di sistema dell'installazione, lanciata dall'installer (già amministratore).
#  1. monitor virtuale (Virtual Display Driver): certificato dell'editore fra quelli fidati (niente finestra
#     «Installare questo software?»), dispositivo Root\MttVDD e driver; poi spento: lo accende l'agent;
#  2. attività pianificata «Vord Cockpit» con i privilegi più elevati: l'icona la lancia senza domande;
#  3. regole del firewall di Windows per il tablet (TCP 47110, ricerca UDP 47112), solo per l'exe dell'agent.
param([Parameter(Mandatory)][string]$Dir, [string]$Utente)
$ErrorActionPreference = 'Stop'
$log = Join-Path $Dir 'installazione.log'
function scrivi($t) { "$(Get-Date -Format s) $t" | Out-File -Append -Encoding utf8 $log }
$hw = 'Root\MttVDD'
$classe = '{4D36E968-E325-11CE-BFC1-08002BE10318}'
$exe = Join-Path $Dir 'VordCockpit.exe'
$drv = Join-Path $Dir 'driver'
$nef = Join-Path $Dir 'driver\nefconc.exe'
# l'utente seduto al PC (anche se l'installer è stato alzato con un altro account amministratore)
if (-not $Utente) { $Utente = (Get-CimInstance Win32_ComputerSystem).UserName }
if (-not $Utente) { $Utente = "$env:USERDOMAIN\$env:USERNAME" }

try {
    # --- 1. monitor virtuale
    $cfg = 'C:\VirtualDisplayDriver'
    New-Item -ItemType Directory -Force $cfg | Out-Null
    if (-not (Test-Path "$cfg\vdd_settings.xml")) { Copy-Item (Join-Path $drv 'vdd_settings.xml') "$cfg\vdd_settings.xml" }

    $firma = Get-AuthenticodeSignature (Join-Path $drv 'mttvdd.cat')
    if ($firma.SignerCertificate) {
        $st = New-Object System.Security.Cryptography.X509Certificates.X509Store('TrustedPublisher', 'LocalMachine')
        $st.Open('ReadWrite'); $st.Add($firma.SignerCertificate); $st.Close()
        scrivi "certificato fidato: $($firma.SignerCertificate.Subject)"
    }
    $d = Get-PnpDevice -Class Display -ErrorAction SilentlyContinue | Where-Object { $_.HardwareID -contains $hw }
    if (-not $d) {
        & $nef --create-device-node --hardware-id $hw --class-name Display --class-guid $classe | Out-Null
        scrivi "dispositivo creato ($LASTEXITCODE)"
    }
    & $nef --install-driver --inf-path (Join-Path $drv 'MttVDD.inf') | Out-Null
    scrivi "driver installato ($LASTEXITCODE)"
    Start-Sleep 2
    $d = Get-PnpDevice -Class Display -ErrorAction SilentlyContinue | Where-Object { $_.HardwareID -contains $hw }
    if (-not $d) { throw 'il monitor virtuale non risulta installato' }
    $d | Disable-PnpDevice -Confirm:$false -ErrorAction SilentlyContinue
    scrivi 'monitor virtuale pronto (spento finché non parte l''agent)'

    # --- 2. attività pianificata
    $az = New-ScheduledTaskAction -Execute $exe -WorkingDirectory $Dir
    $pr = New-ScheduledTaskPrincipal -UserId $Utente -LogonType Interactive -RunLevel Highest
    $im = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit ([TimeSpan]::Zero) -MultipleInstances IgnoreNew
    Register-ScheduledTask -TaskName 'Vord Cockpit' -Action $az -Principal $pr -Settings $im -Force | Out-Null
    scrivi "attività pianificata per $Utente"

    # --- 3. firewall (tutti i profili: il Wi-Fi di casa spesso è «Pubblica»; l'agent vuole comunque il token del QR)
    Get-NetFirewallRule -Group 'Vord Cockpit' -ErrorAction SilentlyContinue | Remove-NetFirewallRule
    New-NetFirewallRule -DisplayName 'Vord Cockpit (tablet)' -Group 'Vord Cockpit' -Direction Inbound -Program $exe -Protocol TCP -LocalPort 47110 -Action Allow -Profile Any | Out-Null
    New-NetFirewallRule -DisplayName 'Vord Cockpit (ricerca)' -Group 'Vord Cockpit' -Direction Inbound -Program $exe -Protocol UDP -LocalPort 47112 -Action Allow -Profile Any | Out-Null
    scrivi 'firewall a posto'
    exit 0
} catch {
    scrivi "ERRORE: $_"
    exit 1
}
