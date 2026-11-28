# Piano: parte video in Rust (al posto di ffmpeg) con qualità adattiva

Stato: PROPOSTO il 23/11; scelte dell'utente fatte (sotto), in attesa dell'ok per partire.

## Perché

- Con ffmpeg da riga di comando la banda non si cambia al volo: va spento e riacceso (scatto + fotogramma intero).
- ffmpeg chiuso di forza con DCS in volo ha bloccato MD711 il 22/11 (nvlddmkm 153).
- Pacchetto per gli amici: un exe di pochi MB invece di ffmpeg (~100 MB).
- Il video resta tutto sulla scheda video, senza copie: meno peso sulla 3070 Ti, già al 99% col TGP.

Non risolve da solo il Wi-Fi lento né la GPU piena: per quelli servono la prova sulla Intel (V3) e la qualità adattiva (V4).

## Come

L'agent in Go resta com'è (QR, server, profili, Lua, aggiornamento automatico). Cambia solo chi fa il video:
`vord-video.exe`, un programma nostro in Rust che l'agent lancia al posto di ffmpeg.

- Cattura: DXGI Desktop Duplication del monitor virtuale, solo il rettangolo degli MFD.
- Conversione colori sulla scheda video (D3D11 Video Processor, BGRA → NV12).
- Codifica: Media Foundation, codificatore H.264 della scheda (NVIDIA, AMD o Intel: lo sceglie Windows);
  se nessuna scheda va, quello software di Windows (sostituisce x264).
- Uscita H.264 annex B su stdout, come ffmpeg oggi: il resto dell'agent e l'app non cambiano.
- Comandi su stdin, al volo: `banda <kbit/s>`, `fps <n>`, `idr`, `fine` (chiusura sempre in ordine).

## Passi

| Passo | Cosa | Dove si prova |
|---|---|---|
| V0 | Rust su docker711 (rustup nella home) e compilazione per Windows (cargo-xwin) | exe che parte su MD711 |
| V1 | `vord-video.exe`: cattura + codifica + stdout, comandi su stdin | MD711 col tablet finto: fps, ritardo, nitidezza come ffmpeg |
| V2 | Agent 0.4.0 usa `vord-video.exe`; ffmpeg tolto del tutto (codice e pacchetto) | MD711: il resto (QR, Lua, aggiornamento) uguale |
| V3 | Prova del monitor virtuale sulla Intel UHD 770 (cattura e codifica fuori dalla 3070 Ti); misura FPS di DCS con e senza | MD711 con DCS in volo e TGP |
| V4 | Qualità adattiva: 6 → 3 → 1,5 Mbit/s, poi 60 → 30 fps se non basta; risale dopo 10 s tranquilli. Segnale di vita ogni secondo dall'agent, l'app aspetta 6 s prima di dire «caduto» | Tablet vero in Wi-Fi, col TGP aperto |
| V5 | Release 0.4.0 su GitHub: niente più ffmpeg nel pacchetto | Aggiornamento automatico 0.3.x → 0.4.0 |

Ogni passo si chiude solo quando è provato; commit pubblico su GitHub solo a V5 (a blocchi, come deciso).

## Scelte dell'utente (23/11)

1. ffmpeg via subito in 0.4.0, niente riserva.
2. Prova sulla Intel (V3) PRIMA della qualità adattiva (V4).
3. Qualità adattiva: prima scende la banda (6 → 3 → 1,5 Mbit/s a 60 fps), poi gli fps (30) solo se non basta;
   risale dopo 10 s tranquilli.

## Esito dei passi

- **V0 (23/11)**: Rust su docker711 (`cargo xwin build --release --target x86_64-pc-windows-msvc` in `video/`).
- **V1 (23/11)**: provato su MD711 col video di prova di ffplay nel monitor virtuale (DCS chiuso), 1910x950 a 60 fps:

  | | fps | Mbit/s* | codifica | codificatore NVIDIA | fotogrammi interi |
  |---|---|---|---|---|---|
  | ffmpeg (h264_nvenc p1) | 60 | 9,6 | ? | 17-23% | 1 al secondo |
  | vord-video (NVIDIA MFT, il più veloce) | 60 | 9,4 | 4-5 ms (max 10) | 10-20% | 1 al secondo |
  | vord-video `--software` | 60 | 16-20 | 5 ms | 0% | 1 al secondo |

  \* il video di prova è rumore puro: tutti superano i 6 Mbit/s chiesti; con gli MFD veri si sta sotto.
  Colori: vord-video scrive nel flusso BT.709 «tv», come converte. Dopo ogni fotogramma un AUD, così l'agent stacca
  subito l'ultima NAL invece di aspettare il fotogramma dopo.
  DA RIVEDERE: il codificatore software non rispetta la banda (riserva rara, PC senza codificatore sulla scheda).
- **V2 (23/11)**: agent 0.4.0 con dentro `vord-video.exe` (go:embed, scritto accanto all'agent all'avvio, così
  l'aggiornamento automatico lo porta da solo); ffmpeg tolto da codice, README e rilascio; `tools/compila-agent.sh`
  compila Rust e poi Go. Provato su MD711 col tablet finto, DCS chiuso: 58-59 fps, primo fotogramma intero 0,38 s.
  Agent chiuso di forza a video acceso: vord-video chiuso da solo in 1,1 s, 0 errori nvlddmkm, opzioni DCS rimesse.
  Le statistiche ogni 5 s vanno solo in agent.log (in console coprirebbero il QR).
- **V4 (23/11, codice fatto, manca il tablet vero)**: `agent/qualita.go` (gradini 6000/60 → 3000/60 → 1500/60 →
  1500/30; giù se un pezzo aspetta più di 150 ms o si salta, al massimo un gradino ogni 2 s; su dopo 10 s tranquilli),
  su un giro suo (lo scrittore può restare fermo proprio quando bisogna scendere); buffer di invio 64 KB; segnale di
  vita `{"tipo":"vita"}` dopo 1 s di silenzio; app 0.4.0 aspetta 6 s (prima 3). AUD tolti prima del tablet.
  Prova col tablet finto (`-lento 2500`, collegamento diretto a 10.0.71.201:47110, senza tunnel SSH che tiene ~2 MB):
  6 → 3 → 1,5 Mbit/s → 30 fps in 4 s, poi di nuovo 6 Mbit/s 60 fps, mai caduto. Codificatore NVIDIA: scendere è
  subito, risalire prende qualche secondo; il video di prova (rumore su ogni pixel) non va sotto ~2,7 Mbit/s a 60 fps.
  Da provare: tablet vero in Wi-Fi col TGP; segnale di vita non ancora visto in azione (il video non tace mai).
- **V3, prima parte (23/11 sera, DCS in volo col TGP, tablet vero in Wi-Fi)**: senza il video la 3070 Ti è al
  93-99% (~235 W); il codificatore NVIDIA segna già 5% da solo (altro programma). Col tablet collegato il video
  andava a 31-59 fps con molti salti e poi si fermava per un minuto (un fotogramma ogni 5 s, anche «schermo nuovo 0/s»):
  il nostro lavoro restava in coda dietro a DCS. Rimedio come OBS: `D3DKMTSetProcessSchedulingPriorityClass` +
  `SetGPUThreadPriority(7)` all'avvio di vord-video (serve l'amministratore, l'agent lo è); `VORD_PRIORITA`
  = normale / alta / tempo-reale. Con «alta» 35 s buoni e poi di nuovo fermo; con «tempo reale» (ora predefinita)
  2,5 minuti a 60 fps fissi, codifica 3,2 ms, 0 salti; l'utente: «tablet e DCS bene». Anche il Wi-Fi ha avuto un buco
  di 2,3 s (app caduta per Read timed out a 6 s). La prova sulla Intel (seconda parte di V3) non si fa: l'utente ha detto «basta così» (23/11), V3 chiuso.
