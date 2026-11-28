package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"

	"vord-cockpit/proto"
)

// Profili degli aerei: un file JSON per aereo in profili/. Per ora dicono quali schermi (viewport di DCS) esportare
// e quanto grandi; i pulsanti (P3) si aggiungeranno qui, così un aereo nuovo non tocca né l'agent né l'app.

//go:embed profili/*.json
var fileProfili embed.FS

type schermoProfilo struct {
	Nome string `json:"nome"` // nome del viewport in DCS
	W    int    `json:"w"`
	H    int    `json:"h"`
}

type profilo struct {
	Aereo    string           `json:"aereo"` // nome del tipo in DCS (LoGetSelfData().Name)
	Titolo   string           `json:"titolo"`
	Schermi  []schermoProfilo `json:"schermi"`
	Pannelli json.RawMessage  `json:"pannelli"`
}

const spazioSchermi = 10 // pixel fra uno schermo e l'altro nel monitor virtuale

func caricaProfili() (map[string]*profilo, error) {
	voci, err := fileProfili.ReadDir("profili")
	if err != nil {
		return nil, err
	}
	out := map[string]*profilo{}
	for _, v := range voci {
		b, err := fileProfili.ReadFile("profili/" + v.Name())
		if err != nil {
			return nil, err
		}
		var p profilo
		if err := json.Unmarshal(b, &p); err != nil {
			return nil, fmt.Errorf("%s: %w", v.Name(), err)
		}
		out[p.Aereo] = &p
	}
	return out, nil
}

// disposizione: dove vanno gli schermi del profilo nel monitor virtuale (in fila da sinistra, in alto) e il
// rettangolo da catturare che li contiene tutti
func (p *profilo) disposizione() (schermi []proto.Schermo, w, h int) {
	x := 0
	for _, s := range p.Schermi {
		schermi = append(schermi, proto.Schermo{Nome: s.Nome, X: x, Y: 0, W: s.W, H: s.H})
		x += s.W + spazioSchermi
		h = max(h, s.H)
	}
	w = x - spazioSchermi
	// il codificatore vuole misure pari
	return schermi, w + w%2, h + h%2
}

// monitorSetup: il file Lua per Saved Games\DCS\Config\MonitorSetup. La vista principale resta sul monitor
// principale (principW x principH); sotto, a y = principH, il monitor virtuale con gli schermi di UN aereo solo:
// alcuni aerei cercano per primi i nomi di altri (il CH-47F prova LEFT_MFCD / RIGHT_MFCD come l'A-10C, e ci mette
// due MFD per nome), quindi si scrive solo l'aereo volato per ultimo e, se cambia, DCS va riavviato.
func monitorSetup(p *profilo, principW, principH int) string {
	var sb strings.Builder
	sb.WriteString("-- Scritto da Vord Cockpit: non modificare a mano (si riscrive a ogni avvio dell'agent e quando cambi aereo)\n")
	sb.WriteString("_ = function(p) return p end\n")
	sb.WriteString("name = _('VordCockpit')\n")
	sb.WriteString("Description = 'Vord Cockpit: vista principale sul monitor principale, schermi dell aereo sul monitor virtuale'\n")
	fmt.Fprintf(&sb, "Viewports = { Center = { x = 0, y = 0, width = %d, height = %d, viewDx = 0, viewDy = 0, aspect = %d / %d } }\n",
		principW, principH, principW, principH)
	schermi, _, _ := p.disposizione()
	fmt.Fprintf(&sb, "-- %s\n", p.Titolo)
	for _, s := range schermi {
		fmt.Fprintf(&sb, "%s = { x = %d, y = %d, width = %d, height = %d }\n", s.Nome, s.X, principH+s.Y, s.W, s.H)
	}
	sb.WriteString("UIMainView = Viewports.Center\nGU_MAIN_VIEWPORT = Viewports.Center\n")
	return sb.String()
}
