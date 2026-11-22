package proto

import "bytes"

// TaglioNAL: divide un flusso H.264 «annex B» (quello che esce da ffmpeg -f h264) in unità NAL, ognuna col suo
// codice d'inizio di 4 byte. Si danno pezzi qualunque con Aggiungi; le unità complete escono man mano.
type TaglioNAL struct {
	buf []byte
}

var inizio4 = []byte{0, 0, 0, 1}

// Aggiungi: aggiunge dati e chiama esci per ogni NAL completa (una NAL è completa quando inizia la successiva)
func (t *TaglioNAL) Aggiungi(dati []byte, esci func(nal []byte)) {
	t.buf = append(t.buf, dati...)
	for {
		a, la := cercaInizio(t.buf, 0)
		if a < 0 {
			// niente inizio: si tengono solo gli ultimi 3 byte (un codice potrebbe essere a metà)
			if len(t.buf) > 3 {
				t.buf = append(t.buf[:0], t.buf[len(t.buf)-3:]...)
			}
			return
		}
		b, _ := cercaInizio(t.buf, a+la)
		if b < 0 {
			if a > 0 {
				t.buf = append(t.buf[:0], t.buf[a:]...)
			}
			return
		}
		corpo := t.buf[a+la : b]
		nal := make([]byte, 0, 4+len(corpo))
		nal = append(append(nal, inizio4...), corpo...)
		esci(nal)
		t.buf = append(t.buf[:0], t.buf[b:]...)
	}
}

// Svuota: l'ultima NAL rimasta (a fine flusso)
func (t *TaglioNAL) Svuota(esci func(nal []byte)) {
	a, la := cercaInizio(t.buf, 0)
	if a >= 0 && len(t.buf) > a+la {
		esci(append(append([]byte{}, inizio4...), t.buf[a+la:]...))
	}
	t.buf = t.buf[:0]
}

// cercaInizio: posizione e lunghezza (3 o 4) del primo codice d'inizio da «da» in poi
func cercaInizio(b []byte, da int) (int, int) {
	if da >= len(b) {
		return -1, 0
	}
	i := bytes.Index(b[da:], []byte{0, 0, 1})
	if i < 0 {
		return -1, 0
	}
	i += da
	if i > da && b[i-1] == 0 {
		return i - 1, 4
	}
	return i, 3
}

// TipoNAL: il tipo dell'unità (5 = IDR, 7 = SPS, 8 = PPS, 1 = fotogramma, 9 = AUD)
func TipoNAL(nal []byte) byte {
	if len(nal) < 5 {
		return 0
	}
	return nal[4] & 0x1f
}
