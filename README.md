# Vord Cockpit

Gli schermi e i pulsanti degli aerei di **DCS World** su un tablet Android, in modo nativo: gli MFD si vedono sul
tablet in video a bassa latenza e i pulsanti attorno si premono col dito.

Primo aereo: **A-10C II** (due MFCD con OSB e rocker, tastiera del CDU). Gli altri aerei si aggiungono con un file di
profilo, senza cambiare l'agent né l'app.

## Come funziona

- **Agent per Windows** (`agent/`, Go). Si apre prima di DCS e si chiude dopo.
  - Accende un monitor virtuale ([Virtual Display Driver](https://github.com/VirtualDrivers/Virtual-Display-Driver))
    e lo mette sotto il monitor principale.
  - Fa disegnare a DCS gli schermi dell'aereo lì (MonitorSetup «VordCockpit»).
  - Li manda al tablet in H.264 con [FFmpeg](https://ffmpeg.org): cattura `ddagrab`, codificatore NVIDIA, AMD o Intel
    scelto da solo.
  - Riceve i tocchi e li passa a DCS attraverso uno script Lua caricato da `Export.lua`.
  - All'uscita rimette le opzioni video di DCS e spegne il monitor virtuale.
- **App Android** (`android/`, Kotlin, Android 11+).
  - Abbinamento col QR mostrato dall'agent, poi collegamento da sola in Wi-Fi o col cavo USB (tethering).
  - Due disposizioni con schede: un MFD per pagina (perfetta per i pieghevoli aperti) oppure MFD affiancati più una
    pagina per CDU/UFC.
  - Cornici realistiche disegnate dal profilo dell'aereo.
- **Profili** (`agent/profili/`): schermi, pannelli e tasti di ogni aereo, con device e comandi di DCS.
- **Protocollo** (`proto/`): TCP 47110 fra tablet e agent, ricerca UDP 47112, comandi verso Lua su UDP 47111,
  aereo attuale da Lua su UDP 47113.

## Compilare

- Agent: `GOOS=windows GOARCH=amd64 go build -o VordCockpit.exe ./agent`. Accanto a `VordCockpit.exe` va messo
  `ffmpeg.exe` (per esempio dalla build «essentials» di gyan.dev). Il monitor virtuale va installato a parte.
- App: `android/build.sh` (JDK 17, Android SDK 35, Gradle 8.10; la chiave di firma si crea a parte).
- Prove: `go test ./...` e, nell'app, i test Gradle (`testDebugUnitTest`).
- `cmd/prova-tablet`: un tablet finto per provare l'agent senza l'app.

## Stato

In sviluppo: agent, app e pulsanti provati con un tablet finto. La prova sul tablet vero deve ancora arrivare.

## Licenza

GPL-3.0 (vedi `LICENSE`). FFmpeg e Virtual Display Driver sono programmi separati con le loro licenze.
