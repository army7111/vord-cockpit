package main

import (
	"fmt"
	"time"
)

// Qualità adattiva (scelta dell'utente del 23/11): quando la rete arranca scende prima la banda, a 60 fotogrammi
// al secondo (immagine meno nitida ma fluida), poi i fotogrammi a 30 solo se non basta. Dopo 10 secondi tranquilli
// risale di un gradino. La rete «arranca» quando i pezzi di video aspettano troppo prima di partire verso il tablet
// (il buffer del sistema è piccolo apposta, così l'attesa si vede subito) o quando si è dovuto saltare.

type gradino struct {
	kbit, fps int
}

var gradini = []gradino{{6000, 60}, {3000, 60}, {1500, 60}, {1500, 30}}

const (
	attesaTroppa  = 150 * time.Millisecond // oltre, la rete non tiene il passo
	pausaDiscesa  = 2 * time.Second        // fra un gradino giù e l'altro: il codificatore deve fare effetto
	calmaSalita   = 10 * time.Second       // tranquilli così a lungo prima di risalire
	periodoMisura = time.Second
)

type regolatore struct {
	livello      int
	ultimoCambio time.Time
	calmoDa      time.Time
}

func nuovoRegolatore(ora time.Time) *regolatore {
	return &regolatore{ultimoCambio: ora, calmoDa: ora}
}

// passo: una misura (attesa più lunga nell'ultimo periodo, salti); ritorna i comandi per vord-video se cambia
func (r *regolatore) passo(ora time.Time, attesaMax time.Duration, saltato bool) (comandi []string, perche string) {
	prima := gradini[r.livello]
	if saltato || attesaMax > attesaTroppa {
		r.calmoDa = ora
		if r.livello < len(gradini)-1 && ora.Sub(r.ultimoCambio) >= pausaDiscesa {
			r.livello++
			perche = fmt.Sprintf("rete lenta (attesa %d ms, salti %v)", attesaMax.Milliseconds(), saltato)
		}
	} else if r.livello > 0 && ora.Sub(r.calmoDa) >= calmaSalita {
		r.livello--
		r.calmoDa = ora
		perche = "rete di nuovo tranquilla"
	}
	if perche == "" {
		return nil, ""
	}
	r.ultimoCambio = ora
	dopo := gradini[r.livello]
	if dopo.kbit != prima.kbit {
		comandi = append(comandi, fmt.Sprintf("banda %d", dopo.kbit))
	}
	if dopo.fps != prima.fps {
		comandi = append(comandi, fmt.Sprintf("fps %d", dopo.fps))
	}
	return comandi, perche
}

func (r *regolatore) descrivi() string {
	g := gradini[r.livello]
	return fmt.Sprintf("%.1f Mbit/s, %d fps", float64(g.kbit)/1000, g.fps)
}
