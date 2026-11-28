// prova-tablet: un tablet finto per provare l'agent senza l'app. Legge l'abbinamento (il JSON del QR), si collega,
// salva il video in un file .h264 per qualche secondo, misura fotogrammi al secondo e banda, manda un tocco di prova.
//
//	go run ./cmd/prova-tablet -abbinamento abbinamento.json -indirizzo 127.0.0.1:47110 -secondi 10 -video prova.h264
//
// Con -lento 2000 -lento-da 5 -lento-per 20 legge al massimo a 2 Mbit/s dal 5° al 25° secondo: un Wi-Fi che non
// regge, per vedere la qualità adattiva dell'agent scendere e poi risalire.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"vord-cockpit/proto"
)

func main() {
	fAbb := flag.String("abbinamento", "abbinamento.json", "JSON del QR")
	fInd := flag.String("indirizzo", "", "host:porta (vuoto = primo IP del QR)")
	fSec := flag.Int("secondi", 10, "durata")
	fVideo := flag.String("video", "prova.h264", "file del video")
	fTocco := flag.String("tocco", "LEFT_MFCD:OSB1", "PANNELLO:TASTO da premere dopo 30 fotogrammi (vuoto = niente)")
	fLento := flag.Int("lento", 0, "kbit/s massimi in lettura durante la rete lenta (0 = mai lenta)")
	fLentoDa := flag.Int("lento-da", 5, "secondo in cui la rete diventa lenta")
	fLentoPer := flag.Int("lento-per", 20, "secondi di rete lenta")
	flag.Parse()

	b, err := os.ReadFile(*fAbb)
	if err != nil {
		log.Fatal(err)
	}
	var a proto.Abbinamento
	if err := json.Unmarshal(b, &a); err != nil {
		log.Fatal(err)
	}
	ind := *fInd
	if ind == "" {
		ind = fmt.Sprintf("%s:%d", a.IP[0], a.Porta)
	}
	inizio := time.Now()
	c, err := net.DialTimeout("tcp", ind, 5*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	ciao, _ := json.Marshal(proto.Ciao{Ciao: 1, Token: a.Token, Nome: "prova-tablet"})
	c.Write(append(ciao, '\n'))
	out, err := os.Create(*fVideo)
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()
	if *fLento > 0 {
		c.(*net.TCPConn).SetReadBuffer(64 << 10) // così la lentezza torna subito indietro verso l'agent
	}
	lim := &limitato{c: c, kbit: *fLento, da: inizio.Add(time.Duration(*fLentoDa) * time.Second),
		a: inizio.Add(time.Duration(*fLentoDa+*fLentoPer) * time.Second)}
	r := bufio.NewReaderSize(lim, 64<<10)
	fine := time.Now().Add(time.Duration(*fSec) * time.Second)
	c.SetReadDeadline(fine)
	var byteVideo, fotogrammi, interi, vite int
	secondo, fotSec, byteSec := time.Now(), 0, 0
	var primo time.Duration
	tocco := false
	for time.Now().Before(fine) {
		tipo, d, err := proto.Leggi(r)
		if err != nil {
			break
		}
		switch tipo {
		case proto.TipoJSON:
			if strings.Contains(string(d), `"vita"`) {
				vite++
			} else {
				log.Printf("agent: %.200s", d)
			}
		case proto.TipoVideo:
			out.Write(d)
			byteVideo += len(d)
			byteSec += len(d)
			if proto.TipoNAL(d) == 1 || proto.TipoNAL(d) == 5 {
				fotSec++
			}
			if time.Since(secondo) >= time.Second {
				stato := ""
				if lim.lento(time.Now()) {
					stato = " (rete lenta)"
				}
				log.Printf("%3.0f s: %2d fps, %.1f Mbit/s%s", time.Since(inizio).Seconds(), fotSec, float64(byteSec)*8/1e6, stato)
				secondo, fotSec, byteSec = time.Now(), 0, 0
			}
			switch proto.TipoNAL(d) {
			case 5:
				interi++
				fotogrammi++
				if primo == 0 {
					primo = time.Since(inizio)
				}
			case 1:
				fotogrammi++
			}
			if !tocco && fotogrammi > 30 && *fTocco != "" {
				tocco = true
				pan, tas, _ := strings.Cut(*fTocco, ":")
				for _, giu := range []bool{true, false} {
					t, _ := json.Marshal(proto.Tocco{Pannello: pan, Tasto: tas, Giu: giu})
					c.Write(append(t, '\n'))
					time.Sleep(150 * time.Millisecond)
				}
				log.Printf("premuto %s", *fTocco)
			}
		}
	}
	durata := time.Since(inizio).Seconds()
	log.Printf("primo fotogramma intero dopo %v; %d fotogrammi (%d interi) in %.1f s = %.1f al secondo; %.1f Mbit/s; %d segnali di vita",
		primo.Round(time.Millisecond), fotogrammi, interi, durata, float64(fotogrammi)/durata, float64(byteVideo)*8/durata/1e6, vite)
}

// limitato: legge al massimo kbit/s fra «da» e «a» (fuori, a tutta velocità)
type limitato struct {
	c      net.Conn
	kbit   int
	da, a  time.Time
	letti  int
	inizio time.Time
}

func (l *limitato) lento(t time.Time) bool { return l.kbit > 0 && t.After(l.da) && t.Before(l.a) }

func (l *limitato) Read(p []byte) (int, error) {
	if !l.lento(time.Now()) {
		l.inizio = time.Time{}
		return l.c.Read(p)
	}
	if l.inizio.IsZero() {
		l.inizio, l.letti = time.Now(), 0
	}
	if len(p) > 4096 {
		p = p[:4096]
	}
	n, err := l.c.Read(p)
	l.letti += n
	// aspetta finché i byte letti stanno nel limite
	if dovuto := time.Duration(float64(l.letti*8) / float64(l.kbit*1000) * float64(time.Second)); dovuto > time.Since(l.inizio) {
		time.Sleep(dovuto - time.Since(l.inizio))
	}
	return n, err
}
