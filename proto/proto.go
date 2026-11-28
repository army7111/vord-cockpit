// Package proto: il protocollo fra l'agent (PC con DCS) e l'app del tablet.
//
// Una connessione TCP sulla porta Porta. Il tablet apre e manda una riga JSON Ciao (con il token dell'abbinamento
// letto dal QR). Poi:
//
//	agent → tablet: messaggi «tipo (1 byte) + lunghezza (4 byte, big endian) + dati»
//	    TipoJSON   un oggetto JSON (Config all'inizio e a ogni cambio, Errore, Vita)
//	    TipoVideo  un'unità NAL H.264 con il suo codice d'inizio (00 00 00 01), così l'app la passa com'è al decoder
//	tablet → agent: righe JSON Tocco (pulsante premuto o lasciato)
//
// La ricerca: il tablet manda in broadcast UDP «VORD?» sulla porta PortaRicerca, l'agent risponde con un Annuncio.
package proto

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
)

const (
	Porta        = 47110
	PortaRicerca = 47112
	Domanda      = "VORD?"

	TipoJSON  byte = 1
	TipoVideo byte = 2

	MaxMessaggio = 8 << 20
)

// Ciao: la prima riga del tablet
type Ciao struct {
	Ciao  int    `json:"ciao"`  // versione del protocollo (1)
	Token string `json:"token"` // dall'abbinamento
	Nome  string `json:"nome"`  // nome del tablet, per il registro
	Larg  int    `json:"larg"`  // pixel del tablet, per scegliere la risoluzione (0 = non detto)
	Alt   int    `json:"alt"`
	// perché era caduto il collegamento precedente, visto dal tablet (per il registro dell'agent)
	Motivo string `json:"motivo,omitempty"`
}

// Schermo: dove sta uno schermo dell'aereo dentro il video
type Schermo struct {
	Nome string `json:"nome"` // nome del viewport di DCS (LEFT_MFCD, ...)
	X    int    `json:"x"`
	Y    int    `json:"y"`
	W    int    `json:"w"`
	H    int    `json:"h"`
}

// Config: cosa manda l'agent all'inizio e quando cambia aereo
type Config struct {
	Tipo    string    `json:"tipo"` // "config"
	Aereo   string    `json:"aereo"`
	VideoW  int       `json:"video_w"`
	VideoH  int       `json:"video_h"`
	FPS     int       `json:"fps"`
	Schermi []Schermo `json:"schermi"`
	// i pannelli dell'aereo (cornici e tasti) come sono nel profilo: l'app li disegna senza sapere che aereo è
	Pannelli json.RawMessage `json:"pannelli,omitempty"`
}

// Errore: qualcosa che l'app deve mostrare
type Errore struct {
	Tipo  string `json:"tipo"` // "errore"
	Testo string `json:"testo"`
}

// Vita: l'agent c'è anche se il video tace (mandato dopo un secondo senza niente da scrivere; l'app aspetta 6 s)
type Vita struct {
	Tipo string `json:"tipo"` // "vita"
}

// Tocco: un pulsante premuto (Giu true) o lasciato (Giu false)
type Tocco struct {
	Pannello string `json:"pannello"` // LEFT_MFCD, RIGHT_MFCD, CDU, ...
	Tasto    string `json:"tasto"`    // OSB1..OSB20, rocker, tasti del CDU: nomi del profilo dell'aereo
	Giu      bool   `json:"giu"`
}

// Annuncio: la risposta alla ricerca
type Annuncio struct {
	Vord  int    `json:"vord"` // 1
	ID    string `json:"id"`   // id dell'agent (dal QR)
	Nome  string `json:"nome"` // nome del PC
	Porta int    `json:"porta"`
}

// Abbinamento: cosa c'è nel QR
type Abbinamento struct {
	Vord  int      `json:"vord"`
	ID    string   `json:"id"`
	Nome  string   `json:"nome"`
	IP    []string `json:"ip"`
	Porta int      `json:"porta"`
	Token string   `json:"token"`
}

// Scrivi: un messaggio agent → tablet
func Scrivi(w io.Writer, tipo byte, dati []byte) error {
	var t [5]byte
	t[0] = tipo
	binary.BigEndian.PutUint32(t[1:], uint32(len(dati)))
	if _, err := w.Write(t[:]); err != nil {
		return err
	}
	_, err := w.Write(dati)
	return err
}

// Leggi: un messaggio agent → tablet
func Leggi(r io.Reader) (byte, []byte, error) {
	var t [5]byte
	if _, err := io.ReadFull(r, t[:]); err != nil {
		return 0, nil, err
	}
	n := binary.BigEndian.Uint32(t[1:])
	if n > MaxMessaggio {
		return 0, nil, errors.New("messaggio troppo grande")
	}
	b := make([]byte, n)
	_, err := io.ReadFull(r, b)
	return t[0], b, err
}
