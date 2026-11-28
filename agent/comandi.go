package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Dai tocchi del tablet ai comandi di DCS: il profilo dell'aereo dice per ogni tasto device e comando
// (clickabledata.lua). Premuto = comando con valore 1 (o «val» del profilo, es. -1); lasciato = comando di stop (rocker) o lo stesso comando con 0.

type tastoDCS struct {
	ID    string  `json:"id"`
	Forma string  `json:"forma"`
	Dev   int     `json:"dev"`
	Cmd   int     `json:"cmd"`
	Stop  int     `json:"stop"`
	Arg   int     `json:"arg"` // manopola: argomento del cockpit da leggere
	Passo float64 `json:"passo"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Dir   int     `json:"dir"`
	Val   float64 `json:"val"` // valore alla pressione (0 = 1; -1 per le metà «giù» di alcuni interruttori)
}

type pannelloDCS struct {
	Nome  string     `json:"nome"`
	Tasti []tastoDCS `json:"tasti"`
}

// indiceComandi: «PANNELLO/TASTO» → tasto, dai pannelli del profilo
func indiceComandi(pannelli json.RawMessage) (map[string]tastoDCS, error) {
	var pp []pannelloDCS
	if len(pannelli) == 0 {
		return map[string]tastoDCS{}, nil
	}
	if err := json.Unmarshal(pannelli, &pp); err != nil {
		return nil, err
	}
	out := map[string]tastoDCS{}
	for _, p := range pp {
		for _, t := range p.Tasti {
			if t.Dev > 0 && t.Cmd > 0 {
				out[p.Nome+"/"+t.ID] = t
			}
		}
	}
	return out, nil
}

// comandoDCS: la riga per lo script Lua («dev comando valore»), vuota se il tasto non è nel profilo
func comandoDCS(indice map[string]tastoDCS, pannello, tasto string, giu bool) string {
	t, ok := indice[pannello+"/"+tasto]
	if !ok {
		return ""
	}
	if t.Forma == "manopola" {
		if !giu {
			return ""
		}
		if t.Arg == 0 {
			// manopola relativa (cursore dell'ABRIS): ogni tocco gira di un passo, niente posizione da leggere
			return fmt.Sprintf("%d %d %g\n", t.Dev, t.Cmd, t.Passo*float64(t.Dir))
		}
		// «R dev comando argomento passo min max verso»: lo script legge dove sta e la sposta di uno scatto
		return fmt.Sprintf("R %d %d %d %g %g %g %d\n", t.Dev, t.Cmd, t.Arg, t.Passo, t.Min, t.Max, t.Dir)
	}
	switch {
	case giu:
		v := t.Val
		if v == 0 {
			v = 1
		}
		return fmt.Sprintf("%d %d %g\n", t.Dev, t.Cmd, v)
	case t.Stop > 0:
		return fmt.Sprintf("%d %d 0\n", t.Dev, t.Stop)
	default:
		return fmt.Sprintf("%d %d 0\n", t.Dev, t.Cmd)
	}
}

// rigaExport: la riga che carica lo script da Export.lua (con pcall: se manca, DCS non se ne accorge)
const rigaExport = `pcall(function() local vordlfs=require('lfs'); dofile(vordlfs.writedir()..'Scripts/VordCockpit/VordCockpit.lua'); end) -- Vord Cockpit`

// conRigaExport: il testo di Export.lua con la riga di Vord Cockpit (aggiunta in fondo se non c'è già)
func conRigaExport(t string) (string, bool) {
	if strings.Contains(t, "Scripts/VordCockpit/VordCockpit.lua") {
		return t, false
	}
	if t != "" && !strings.HasSuffix(t, "\n") {
		t += "\n"
	}
	return t + "\n" + rigaExport + "\n", true
}
