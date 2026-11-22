// prova-tablet: un tablet finto per provare l'agent senza l'app. Legge l'abbinamento (il JSON del QR), si collega,
// salva il video in un file .h264 per qualche secondo, misura fotogrammi al secondo e banda, manda un tocco di prova.
//
//	go run ./cmd/prova-tablet -abbinamento abbinamento.json -indirizzo 127.0.0.1:47110 -secondi 10 -video prova.h264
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
	fTocco := flag.String("tocco", "LEFT_MFCD:OSB1", "PANNELLO:TASTO da premere dopo 30 fotogrammi")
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
	r := bufio.NewReaderSize(c, 1<<20)
	fine := time.Now().Add(time.Duration(*fSec) * time.Second)
	c.SetReadDeadline(fine)
	var byteVideo, fotogrammi, interi int
	var primo time.Duration
	tocco := false
	for time.Now().Before(fine) {
		tipo, d, err := proto.Leggi(r)
		if err != nil {
			break
		}
		switch tipo {
		case proto.TipoJSON:
			log.Printf("agent: %s", d)
		case proto.TipoVideo:
			out.Write(d)
			byteVideo += len(d)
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
			if !tocco && fotogrammi > 30 {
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
	log.Printf("primo fotogramma intero dopo %v; %d fotogrammi (%d interi) in %.1f s = %.1f al secondo; %.1f Mbit/s",
		primo.Round(time.Millisecond), fotogrammi, interi, durata, float64(fotogrammi)/durata, float64(byteVideo)*8/durata/1e6)
}
