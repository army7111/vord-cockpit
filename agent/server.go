package main

import (
	"bufio"
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"vord-cockpit/proto"
)

// Il server: un tablet alla volta (scelta dell'utente: più tablet dopo, se lo chiedono). Il video parte quando il
// tablet si collega e si ferma quando se ne va, così senza tablet la scheda video non lavora per niente.

const (
	codaVideo      = 60 // NAL in attesa verso il tablet (~1 s); oltre si salta fino al prossimo fotogramma intero
	portaTocchiLua = 47111
	portaAereoLua  = 47113 // lo script Lua dice qui in che aereo sei seduto
)

type server struct {
	conf     *configurazione
	cfgVideo func() (proto.Config, []string, error) // config per il tablet e argomenti di ffmpeg
	ffmpeg   string

	profili map[string]*profilo

	mu      sync.Mutex
	attuale *cliente
	tocchi  *net.UDPConn
	aereo   *profilo
	indice  map[string]tastoDCS
}

// scegliAereo: il profilo attuale (e l'indice dei comandi); se cambia, il tablet si ricollega e riceve la config nuova
func (s *server) scegliAereo(p *profilo) {
	ix, err := indiceComandi(p.Pannelli)
	if err != nil {
		log.Printf("profilo %s: tasti non leggibili: %v", p.Aereo, err)
		ix = map[string]tastoDCS{}
	}
	s.mu.Lock()
	cambiato := s.aereo != p
	s.aereo, s.indice = p, ix
	cl := s.attuale
	s.mu.Unlock()
	if cambiato && cl != nil {
		log.Printf("aereo: %s, ricollego il tablet con gli schermi nuovi", p.Titolo)
		cl.fine()
	}
}

func (s *server) aereoAttuale() *profilo {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.aereo
}

// ascoltaAereo: le righe «AEREO <nome>» dello script Lua
func (s *server) ascoltaAereo(ctx context.Context) {
	u, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: portaAereoLua})
	if err != nil {
		log.Printf("aereo: %v (resta l'aereo di partenza)", err)
		return
	}
	go func() { <-ctx.Done(); u.Close() }()
	buf := make([]byte, 256)
	ultimo := ""
	for {
		n, _, err := u.ReadFromUDP(buf)
		if err != nil {
			return
		}
		riga := strings.TrimSpace(string(buf[:n]))
		if !strings.HasPrefix(riga, "AEREO") {
			continue
		}
		nome := strings.TrimSpace(strings.TrimPrefix(riga, "AEREO"))
		if nome == ultimo {
			continue
		}
		ultimo = nome
		if nome == "" {
			continue
		}
		if p := s.profili[nome]; p != nil {
			s.scegliAereo(p)
		} else {
			log.Printf("aereo: %s non ha ancora un profilo in Vord Cockpit", nome)
		}
	}
}

type cliente struct {
	conn  net.Conn
	nome  string
	video chan []byte
	fine  context.CancelFunc
	ctx   context.Context
}

func (s *server) ascolta(ctx context.Context) error {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", proto.Porta))
	if err != nil {
		return err
	}
	go func() { <-ctx.Done(); l.Close() }()
	if u, err := net.DialUDP("udp", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: portaTocchiLua}); err == nil {
		s.tocchi = u
	}
	go s.ricerca(ctx)
	go s.ascoltaAereo(ctx)
	for {
		c, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		go s.nuovo(ctx, c)
	}
}

func (s *server) nuovo(ctx context.Context, c net.Conn) {
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	r := bufio.NewReader(c)
	riga, err := r.ReadBytes('\n')
	var ciao proto.Ciao
	if err != nil || json.Unmarshal(riga, &ciao) != nil || ciao.Ciao != 1 {
		c.Close()
		return
	}
	if subtle.ConstantTimeCompare([]byte(ciao.Token), []byte(s.conf.Token)) != 1 {
		log.Printf("tablet %q da %s: token sbagliato (va rifatto l'abbinamento col QR)", ciao.Nome, c.RemoteAddr())
		b, _ := json.Marshal(proto.Errore{Tipo: "errore", Testo: "Abbinamento non valido: inquadra di nuovo il QR"})
		proto.Scrivi(c, proto.TipoJSON, b)
		c.Close()
		return
	}
	c.SetReadDeadline(time.Time{})
	cfg, argomenti, err := s.cfgVideo()
	if err != nil {
		b, _ := json.Marshal(proto.Errore{Tipo: "errore", Testo: err.Error()})
		proto.Scrivi(c, proto.TipoJSON, b)
		c.Close()
		return
	}
	cctx, fine := context.WithCancel(ctx)
	cl := &cliente{conn: c, nome: ciao.Nome, video: make(chan []byte, codaVideo), fine: fine, ctx: cctx}
	s.mu.Lock()
	if s.attuale != nil {
		log.Printf("tablet %q sostituito da %q", s.attuale.nome, ciao.Nome)
		s.attuale.fine()
	}
	s.attuale = cl
	s.mu.Unlock()
	log.Printf("tablet %q collegato da %s", ciao.Nome, c.RemoteAddr())
	go func() { <-cctx.Done(); c.Close() }()
	b, _ := json.Marshal(cfg)
	if err := proto.Scrivi(c, proto.TipoJSON, b); err != nil {
		fine()
	}
	go s.scrittore(cl)
	go s.video(cl, argomenti)
	s.lettore(cl, r)
	fine()
	s.mu.Lock()
	if s.attuale == cl {
		s.attuale = nil
	}
	s.mu.Unlock()
	log.Printf("tablet %q scollegato", ciao.Nome)
}

// video: ffmpeg per questo tablet; le NAL vanno nella coda, se è piena si salta fino al prossimo fotogramma intero
func (s *server) video(cl *cliente, argomenti []string) {
	var tg proto.TaglioNAL
	var sps, pps []byte
	salta := false
	metti := func(nal []byte) bool {
		select {
		case cl.video <- nal:
			return true
		default:
			return false
		}
	}
	invia := func(nal []byte) {
		t := proto.TipoNAL(nal)
		switch t {
		case 7:
			sps = nal
		case 8:
			pps = nal
		}
		if salta {
			if t != 5 { // si riparte da un fotogramma intero (IDR), con SPS e PPS davanti
				return
			}
			if len(cl.video) > codaVideo/2 {
				return // la coda non si è ancora svuotata: si aspetta il prossimo
			}
			if sps != nil && pps != nil && metti(sps) && metti(pps) {
				salta = false
			} else {
				return
			}
		}
		if !metti(nal) {
			if !salta {
				log.Printf("video: la rete verso il tablet rallenta, salto fino al prossimo fotogramma intero")
			}
			salta = true
		}
	}
	err := avviaVideo(cl.ctx, s.ffmpeg, argomenti, func(b []byte) { tg.Aggiungi(b, invia) })
	if cl.ctx.Err() == nil {
		log.Printf("video: ffmpeg finito: %v", err)
		b, _ := json.Marshal(proto.Errore{Tipo: "errore", Testo: "Il video si è fermato: guarda la finestra dell'agent"})
		cl.video <- append([]byte{0xff}, b...) // segnale per lo scrittore
		time.Sleep(time.Second)
		cl.fine()
	}
}

func (s *server) scrittore(cl *cliente) {
	w := bufio.NewWriterSize(cl.conn, 256<<10)
	for {
		select {
		case <-cl.ctx.Done():
			return
		case nal := <-cl.video:
			cl.conn.SetWriteDeadline(time.Now().Add(4 * time.Second))
			var err error
			if len(nal) > 0 && nal[0] == 0xff {
				err = proto.Scrivi(w, proto.TipoJSON, nal[1:])
			} else {
				err = proto.Scrivi(w, proto.TipoVideo, nal)
			}
			if err == nil && len(cl.video) == 0 {
				err = w.Flush()
			}
			if err != nil {
				cl.fine()
				return
			}
		}
	}
}

// lettore: i tocchi del tablet, girati allo script Lua in DCS (UDP locale: «PANNELLO TASTO 1|0»)
func (s *server) lettore(cl *cliente, r *bufio.Reader) {
	for {
		riga, err := r.ReadBytes('\n')
		if err != nil {
			return
		}
		var t proto.Tocco
		if json.Unmarshal(riga, &t) != nil || t.Pannello == "" || t.Tasto == "" {
			continue
		}
		s.mu.Lock()
		msg := comandoDCS(s.indice, t.Pannello, t.Tasto, t.Giu)
		s.mu.Unlock()
		if os.Getenv("VORD_TOCCHI") != "" {
			log.Printf("tocco: %s/%s %v → %q", t.Pannello, t.Tasto, t.Giu, msg)
		}
		if msg != "" && s.tocchi != nil {
			s.tocchi.Write([]byte(msg))
		}
	}
}

// ricerca: risponde «VORD?» in broadcast con l'annuncio
func (s *server) ricerca(ctx context.Context) {
	u, err := net.ListenUDP("udp4", &net.UDPAddr{Port: proto.PortaRicerca})
	if err != nil {
		log.Printf("ricerca: %v (il tablet userà gli indirizzi del QR)", err)
		return
	}
	go func() { <-ctx.Done(); u.Close() }()
	ann, _ := json.Marshal(proto.Annuncio{Vord: 1, ID: s.conf.ID, Nome: nomePC(), Porta: proto.Porta})
	buf := make([]byte, 64)
	for {
		n, da, err := u.ReadFromUDP(buf)
		if err != nil {
			return
		}
		if string(buf[:n]) == proto.Domanda {
			u.WriteToUDP(ann, da)
		}
	}
}

func nomePC() string {
	n, _ := os.Hostname()
	return n
}
