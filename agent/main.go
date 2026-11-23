// Vord Cockpit — agent per Windows: porta gli schermi degli aerei di DCS sul tablet Android e riporta a DCS i
// pulsanti toccati. Si apre prima di DCS e si chiude dopo (scelta dell'utente: niente icona vicino all'orologio).
//
// All'avvio: accende il monitor virtuale e lo mette sotto il principale, scrive il MonitorSetup «VordCockpit» e
// lo sceglie nelle opzioni di DCS (ricordando com'erano), mostra il QR per abbinare il tablet. Alla chiusura rimette
// le opzioni di DCS e spegne il monitor virtuale.
package main

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"vord-cockpit/proto"
)

const versione = "0.3.0"

func main() {
	if err := avvia(); err != nil {
		log.Printf("ERRORE: %v", err)
		fmt.Println("\nPremi Invio per chiudere.")
		fmt.Scanln()
		os.Exit(1)
	}
}

func avvia() error {
	conf, err := caricaConfigurazione()
	if err != nil {
		return err
	}
	if f, err := os.OpenFile(filepath.Join(cartellaAgent(), "agent.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		log.SetOutput(io.MultiWriter(os.Stdout, f))
	}
	log.SetFlags(log.Ltime)
	log.Printf("Vord Cockpit %s", versione)
	if aggiornaSeServe() {
		os.Exit(0) // è partita la versione nuova, nella stessa finestra
	}

	ffmpeg, err := trovaFfmpeg()
	if err != nil {
		return err
	}
	profili, err := caricaProfili()
	if err != nil {
		return err
	}

	// se l'agent si era chiuso male la volta prima, le opzioni vecchie sono ancora in config.json: prima si rimettono
	ripristinaOpzioni(conf)

	principW, principH, adattatore, uscita, err := preparaSchermo()
	if err != nil {
		chiudiSchermo()
		return err
	}
	fine := func() {
		log.Printf("chiusura: rimetto le opzioni di DCS e spengo il monitor virtuale")
		ripristinaOpzioni(conf)
		chiudiSchermo()
	}
	suChiusura(fine)
	defer fine()

	if err := preparaDCS(conf, profili, principW, principH); err != nil {
		return err
	}
	if dcsAperto() {
		log.Printf("ATTENZIONE: DCS è già aperto. Chiudilo e riaprilo, così usa gli schermi di Vord Cockpit.")
	}

	cod, err := sceltaCodificatore(ffmpeg, adattatore, uscita)
	if err != nil {
		return err
	}
	log.Printf("video: codificatore %s", nomiCodificatori[cod])

	qr, testo, err := qrAbbinamento(conf)
	if err != nil {
		return err
	}
	fmt.Println()
	fmt.Print(qr)
	fmt.Printf("\nInquadra il QR con l'app Vord Cockpit sul tablet.\nIndirizzi di questo PC: %s (porta %d)\n\n",
		strings.Join(indirizziLocali(), ", "), proto.Porta)
	os.WriteFile(filepath.Join(cartellaAgent(), "abbinamento.json"), []byte(testo), 0o600)

	s := &server{conf: conf, ffmpeg: ffmpeg, profili: profili}
	s.scegliAereo(profili["A-10C_2"]) // finché lo script Lua non dice in che aereo sei
	s.cfgVideo = func() (proto.Config, []string, error) {
		aereo := s.aereoAttuale()
		schermi, w, h := aereo.disposizione()
		const fps = 60
		return proto.Config{Tipo: "config", Aereo: aereo.Aereo, VideoW: w, VideoH: h, FPS: fps, Schermi: schermi, Pannelli: aereo.Pannelli},
			argomentiFfmpeg(cod, adattatore, uscita, 0, 0, w, h, fps), nil
	}

	ctx, ferma := signal.NotifyContext(context.Background(), os.Interrupt)
	defer ferma()
	log.Printf("pronto: aspetto il tablet")
	return s.ascolta(ctx)
}

// trovaFfmpeg: ffmpeg.exe accanto all'agent (o in ffmpeg\bin), altrimenti quello nel PATH
func trovaFfmpeg() (string, error) {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	for _, p := range []string{filepath.Join(dir, "ffmpeg.exe"), filepath.Join(dir, "ffmpeg", "bin", "ffmpeg.exe")} {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("ffmpeg.exe non trovato accanto all'agent (%s)", dir)
}

// preparaDCS: MonitorSetup scritto e scelto nelle opzioni video (le opzioni vecchie restano in config.json)
func preparaDCS(conf *configurazione, profili map[string]*profilo, principW, principH int) error {
	dir, err := cartellaDCS()
	if err != nil {
		return err
	}
	ms := filepath.Join(dir, "Config", "MonitorSetup")
	if err := os.MkdirAll(ms, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(ms, "VordCockpit.lua"), []byte(monitorSetup(profili, principW, principH)), 0o644); err != nil {
		return err
	}
	if err := installaLua(dir); err != nil {
		return err
	}
	fo := filepath.Join(dir, "Config", "options.lua")
	b, err := os.ReadFile(fo)
	if err != nil {
		return err
	}
	prima, err := leggiOpzioni(string(b))
	if err != nil {
		return err
	}
	altV := 0
	for _, p := range profili {
		_, _, h := p.disposizione()
		altV = max(altV, h)
	}
	nuove := map[string]string{
		"width":             fmt.Sprint(principW),
		"height":            fmt.Sprint(principH + altV),
		"multiMonitorSetup": `"VordCockpit"`,
		"fullScreen":        "false",
	}
	t, err := scriviOpzioni(string(b), nuove)
	if err != nil {
		return err
	}
	conf.OpzioniPrima, conf.FileOpzioni = prima, fo
	if err := conf.salva(); err != nil {
		return err
	}
	if err := scriviSicuro(fo, []byte(t)); err != nil {
		return err
	}
	log.Printf("DCS: %s, schermi di Vord Cockpit scelti (finestra %dx%d)", dir, principW, principH+altV)
	return nil
}

// ripristinaOpzioni: rimette in options.lua i valori di prima, se l'agent li aveva cambiati
func ripristinaOpzioni(conf *configurazione) {
	if len(conf.OpzioniPrima) == 0 || conf.FileOpzioni == "" {
		return
	}
	b, err := os.ReadFile(conf.FileOpzioni)
	if err == nil {
		var t string
		if t, err = scriviOpzioni(string(b), conf.OpzioniPrima); err == nil {
			err = scriviSicuro(conf.FileOpzioni, []byte(t))
		}
	}
	if err != nil {
		log.Printf("DCS: opzioni non rimesse: %v", err)
		return
	}
	conf.OpzioniPrima, conf.FileOpzioni = nil, ""
	conf.salva()
	log.Printf("DCS: opzioni video rimesse come prima")
}

func scriviSicuro(f string, b []byte) error {
	tmp := f + ".vord.tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	for i := 0; i < 5; i++ { // DCS può tenere il file aperto un attimo
		if err := os.Rename(tmp, f); err == nil {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return os.Rename(tmp, f)
}

//go:embed lua/VordCockpit.lua
var scriptLua []byte

// installaLua: lo script in Scripts\VordCockpit (sempre l'ultima versione) e la riga in Export.lua (una volta sola,
// scelta dell'utente: resta anche senza agent, e senza agent lo script non fa niente)
func installaLua(dir string) error {
	sd := filepath.Join(dir, "Scripts", "VordCockpit")
	if err := os.MkdirAll(sd, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(sd, "VordCockpit.lua"), scriptLua, 0o644); err != nil {
		return err
	}
	fe := filepath.Join(dir, "Scripts", "Export.lua")
	b, err := os.ReadFile(fe)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	t, cambiato := conRigaExport(string(b))
	if !cambiato {
		return nil
	}
	if len(b) > 0 {
		if err := os.WriteFile(fe+".prima-di-vord", b, 0o644); err != nil {
			return err
		}
	}
	if err := scriviSicuro(fe, []byte(t)); err != nil {
		return err
	}
	log.Printf("DCS: script dei pulsanti aggiunto a Export.lua (copia di prima: Export.lua.prima-di-vord)")
	return nil
}
