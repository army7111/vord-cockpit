# Vord Cockpit

Gli schermi e i pulsanti degli aerei di **DCS World** su un tablet Android, in modo nativo: gli MFD si vedono sul
tablet in video a bassa latenza e i pulsanti attorno si premono col dito.

Primo aereo: **A-10C II** (due MFCD con OSB e rocker, tastiera del CDU). Gli altri aerei si aggiungono con un file di
profilo, senza cambiare l'agent né l'app.

## Installare

1. **PC**: scarica `VordCockpitSetup.exe` dall'[ultima Release](https://github.com/army7111/vord-cockpit/releases/latest)
   e aprilo (prima chiudi DCS). Installa il programma, il monitor virtuale e le regole del firewall; si toglie da
   Impostazioni → App.
2. **Ogni volta che voli**: apri **Vord Cockpit** dall'icona sul desktop, poi DCS.
3. **Tablet** (la prima volta): nella finestra di Vord Cockpit inquadra il primo QR con la fotocamera e installa l'app
   (Android 11 o successivo; consenti l'installazione da fonti sconosciute), poi dall'app inquadra il secondo QR per
   abbinarlo. PC e tablet devono stare nella stessa rete (Wi-Fi o cavo USB col tethering).

Agent e app poi si aggiornano da soli.

## Come funziona

- **Agent per Windows** (`agent/`, Go). Si apre prima di DCS e si chiude dopo.
  - Accende un monitor virtuale ([Virtual Display Driver](https://github.com/VirtualDrivers/Virtual-Display-Driver))
    e lo mette sotto il monitor principale.
  - Fa disegnare a DCS gli schermi dell'aereo lì (MonitorSetup «VordCockpit»).
  - Li manda al tablet in H.264 con `vord-video` (`video/`, Rust): cattura con Desktop Duplication, conversione e
    codifica sulla scheda video con Media Foundation (NVIDIA, AMD o Intel, scelto da solo; se nessuna va, quello
    software di Windows). È dentro l'agent: un solo exe.
  - Riceve i tocchi e li passa a DCS attraverso uno script Lua caricato da `Export.lua`.
  - All'uscita rimette le opzioni video di DCS e spegne il monitor virtuale.
- **App Android** (`android/`, Kotlin, Android 11+).
  - Abbinamento col QR mostrato dall'agent, poi collegamento da sola in Wi-Fi o col cavo USB (tethering).
  - Due disposizioni con schede: un MFD per pagina (perfetta per i pieghevoli aperti) oppure MFD affiancati più una
    pagina per CDU/UFC.
  - Cornici realistiche disegnate dal profilo dell'aereo.
- **Profili** (`agent/profili/`): schermi, pannelli e tasti di ogni aereo, con device e comandi di DCS. Oggi A-10C II,
  F-16C (MFD e ICP), F/A-18C (DDI, AMPCD e UFC), F-14B e F-14B Upgrade (pilota e RIO), Ka-50 (Black Shark 2 e 3:
  Shkval, ABRIS, PVI-800) e CH-47F (posto del pilota: 3 MFD e CDU), generati da
  `tools/profilo_*.py`. Le manopole si girano coi riquadri ◀ ▶ accanto al pomello. In DCS ci sono gli schermi di un
  aereo solo, l'ultimo volato (alcuni aerei usano gli stessi nomi di altri): cambiando aereo DCS va riavviato una volta.
- **Protocollo** (`proto/`): TCP 47110 fra tablet e agent, ricerca UDP 47112, comandi verso Lua su UDP 47111,
  aereo attuale da Lua su UDP 47113.

## Compilare

- Agent: `tools/compila-agent.sh` (Go e Rust con [cargo-xwin](https://github.com/rust-cross/cargo-xwin): prima
  `vord-video.exe`, poi l'agent che lo contiene).
- Installer: `tools/installer.sh agent.exe VordCockpitSetup.exe` (NSIS: `apt install nsis`); driver del monitor
  virtuale e `nefconc` in `installer/terzi/`, con le loro licenze MIT.
- App: `android/build.sh` (JDK 17, Android SDK 35, Gradle 8.10; la chiave di firma si crea a parte).
- Prove: `go test ./...` e, nell'app, i test Gradle (`testDebugUnitTest`).
- `cmd/prova-tablet`: un tablet finto per provare l'agent senza l'app.

## Stato

Prima release per gli amici (0.7.0). A-10C II provato sul tablet vero; gli altri profili vanno ancora provati in volo:
le posizioni di alcuni comandi possono cambiare.

## Licenza

GPL-3.0 (vedi `LICENSE`). Virtual Display Driver e nefcon sono programmi separati con licenza MIT
(`installer/terzi/`).
