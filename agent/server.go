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
	"sync/atomic"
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
	conf      *configurazione
	cfgVideo  func() (proto.Config, []string, error) // config per il tablet e argomenti di vord-video
	vordVideo string                                 // vord-video.exe

	profili map[string]*profilo

	mu      sync.Mutex
	attuale *cliente
	tocchi  *net.UDPConn
	aereo   *profilo
	indice  map[string]tastoDCS

	// gli schermi scritti nel MonitorSetup di DCS (un aereo solo) e quando sono cambiati con DCS già aperto
	dirDCS             string
	principW, principH int
	schermiDCS         *profilo
	cambiatiSchermi    time.Time
}

// cambiaSchermiDCS: l'aereo nuovo ha schermi diversi da quelli nel MonitorSetup: si riscrive, e DCS li userà dal
// prossimo avvio (l'app lo dice finché DCS non riparte)
func (s *server) cambiaSchermiDCS(p *profilo) {
	if err := scriviMonitorSetup(s.dirDCS, p, s.principW, s.principH); err != nil {
		log.Printf("DCS: MonitorSetup per %s non scritto: %v", p.Titolo, err)
		return
	}
	s.mu.Lock()
	s.schermiDCS, s.cambiatiSchermi = p, time.Now()
	s.conf.Aereo = p.Aereo
	s.mu.Unlock()
	if err := s.conf.salva(); err != nil {
		log.Printf("configurazione: %v", err)
	}
	log.Printf("DCS: schermi del %s scritti; si vedono dal prossimo avvio di DCS", p.Titolo)
}

// daRiavviare: gli schermi sono cambiati dopo che DCS è partito (quindi DCS usa ancora quelli vecchi)
func (s *server) daRiavviare() bool {
	s.mu.Lock()
	quando := s.cambiatiSchermi
	s.mu.Unlock()
	if quando.IsZero() {
		return false
	}
	if avvio := avvioDCS(); avvio.IsZero() || avvio.After(quando) {
		s.mu.Lock()
		s.cambiatiSchermi = time.Time{}
		s.mu.Unlock()
		return false
	}
	return true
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
			s.mu.Lock()
			diversi := s.schermiDCS != p
			s.mu.Unlock()
			if diversi {
				s.cambiaSchermiDCS(p)
			}
			s.scegliAereo(p)
		} else {
			log.Printf("aereo: %s non ha ancora un profilo in Vord Cockpit", nome)
		}
	}
}

type cliente struct {
	conn    net.Conn
	nome    string
	video   chan pezzo
	comandi chan string // verso vord-video (banda, fps)
	saltato atomic.Bool // la coda era piena e si è saltato fino al prossimo fotogramma intero
	// per la qualità adattiva: l'attesa più lunga di un pezzo (in coda + uscita) e da quando lo scrittore è fermo
	// su una scrittura (0 = non sta scrivendo), in nanosecondi
	attesaMax atomic.Int64
	scriveDa  atomic.Int64
	fine      context.CancelFunc
	ctx       context.Context
}

// pezzo: una NAL (o, se inizia con 0xff, un JSON per il tablet) e quando è entrata in coda
type pezzo struct {
	b []byte
	t time.Time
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
	if tc, ok := c.(*net.TCPConn); ok {
		// buffer di invio piccolo (~85 ms a 6 Mbit/s): se la rete non tiene, l'attesa si vede subito in coda e la
		// qualità scende, invece di accumulare secondi di ritardo nascosti nel sistema
		tc.SetWriteBuffer(64 << 10)
	}
	cfg, argomenti, err := s.cfgVideo()
	if err != nil {
		b, _ := json.Marshal(proto.Errore{Tipo: "errore", Testo: err.Error()})
		proto.Scrivi(c, proto.TipoJSON, b)
		c.Close()
		return
	}
	cctx, fine := context.WithCancel(ctx)
	cl := &cliente{conn: c, nome: ciao.Nome, video: make(chan pezzo, codaVideo), comandi: make(chan string, 8), fine: fine, ctx: cctx}
	s.mu.Lock()
	if s.attuale != nil {
		log.Printf("tablet %q sostituito da %q", s.attuale.nome, ciao.Nome)
		s.attuale.fine()
	}
	s.attuale = cl
	s.mu.Unlock()
	log.Printf("tablet %q collegato da %s", ciao.Nome, c.RemoteAddr())
	if ciao.Motivo != "" {
		log.Printf("tablet %q: il collegamento prima era caduto per «%s»", ciao.Nome, ciao.Motivo)
	}
	go func() { <-cctx.Done(); c.Close() }()
	b, _ := json.Marshal(cfg)
	if err := proto.Scrivi(c, proto.TipoJSON, b); err != nil {
		fine()
	}
	if s.daRiavviare() {
		b, _ := json.Marshal(proto.Errore{Tipo: "errore", Testo: "Riavvia DCS: gli schermi di questo aereo arrivano dopo il riavvio"})
		proto.Scrivi(c, proto.TipoJSON, b)
	}
	go s.scrittore(cl)
	go s.regola(cl)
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

// video: vord-video per questo tablet; le NAL vanno nella coda, se è piena si salta fino al prossimo fotogramma intero
func (s *server) video(cl *cliente, argomenti []string) {
	var tg proto.TaglioNAL
	var sps, pps []byte
	salta := false
	metti := func(nal []byte) bool {
		select {
		case cl.video <- pezzo{nal, time.Now()}:
			return true
		default:
			return false
		}
	}
	invia := func(nal []byte) {
		t := proto.TipoNAL(nal)
		if t == 9 {
			return // AUD: vord-video lo mette solo perché l'ultima NAL di ogni fotogramma parta subito
		}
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
			cl.saltato.Store(true)
			if !salta {
				log.Printf("video: la rete verso il tablet rallenta, salto fino al prossimo fotogramma intero")
			}
			salta = true
		}
	}
	err := avviaVideo(cl.ctx, s.vordVideo, argomenti, cl.comandi, func(b []byte) { tg.Aggiungi(b, invia) })
	if cl.ctx.Err() == nil {
		log.Printf("video: vord-video finito: %v", err)
		b, _ := json.Marshal(proto.Errore{Tipo: "errore", Testo: "Il video si è fermato: guarda la finestra dell'agent"})
		cl.video <- pezzo{append([]byte{0xff}, b...), time.Now()} // segnale per lo scrittore
		time.Sleep(time.Second)
		cl.fine()
	}
}

func (s *server) scrittore(cl *cliente) {
	w := bufio.NewWriterSize(cl.conn, 256<<10)
	vita, _ := json.Marshal(proto.Vita{Tipo: "vita"})
	tic := time.NewTicker(periodoMisura)
	defer tic.Stop()
	ultimaScrittura := time.Now()
	scrivi := func(tipo byte, b []byte) error {
		cl.scriveDa.Store(time.Now().UnixNano())
		defer cl.scriveDa.Store(0)
		cl.conn.SetWriteDeadline(time.Now().Add(4 * time.Second))
		err := proto.Scrivi(w, tipo, b)
		if err == nil && len(cl.video) == 0 {
			err = w.Flush()
		}
		ultimaScrittura = time.Now()
		return err
	}
	for {
		var err error
		select {
		case <-cl.ctx.Done():
			return
		case p := <-cl.video:
			if len(p.b) > 0 && p.b[0] == 0xff {
				err = scrivi(proto.TipoJSON, p.b[1:])
			} else {
				err = scrivi(proto.TipoVideo, p.b)
			}
			a := int64(time.Since(p.t)) // in coda più il tempo per uscire
			for v := cl.attesaMax.Load(); a > v && !cl.attesaMax.CompareAndSwap(v, a); v = cl.attesaMax.Load() {
			}
		case ora := <-tic.C:
			// segnale di vita: se il video tace da un secondo, il tablet sa comunque che l'agent c'è
			if ora.Sub(ultimaScrittura) >= periodoMisura {
				err = scrivi(proto.TipoJSON, vita)
			}
		}
		if err != nil {
			cl.fine()
			return
		}
	}
}

// regola: la qualità adattiva, su un giro suo (lo scrittore può restare fermo secondi su una rete bloccata, ed è
// proprio allora che bisogna scendere)
func (s *server) regola(cl *cliente) {
	tic := time.NewTicker(periodoMisura)
	defer tic.Stop()
	reg := nuovoRegolatore(time.Now())
	for {
		select {
		case <-cl.ctx.Done():
			return
		case ora := <-tic.C:
			a := time.Duration(cl.attesaMax.Swap(0))
			if da := cl.scriveDa.Load(); da != 0 {
				a = max(a, ora.Sub(time.Unix(0, da)))
			}
			if comandi, perche := reg.passo(ora, a, cl.saltato.Swap(false)); comandi != nil {
				log.Printf("video: %s → %s", perche, reg.descrivi())
				for _, c := range comandi {
					select {
					case cl.comandi <- c:
					default:
					}
				}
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
