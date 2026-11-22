package proto

import (
	"bytes"
	"testing"
)

func TestScriviLeggi(t *testing.T) {
	var b bytes.Buffer
	if err := Scrivi(&b, TipoJSON, []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	tipo, d, err := Leggi(&b)
	if err != nil || tipo != TipoJSON || string(d) != `{"a":1}` {
		t.Fatalf("letto %d %q %v", tipo, d, err)
	}
}

func TestTaglioNAL(t *testing.T) {
	flusso := []byte{0, 0, 0, 1, 0x67, 1, 2, 0, 0, 1, 0x68, 3, 0, 0, 0, 1, 0x65, 4, 5, 6}
	for passo := 1; passo <= len(flusso); passo++ {
		var tg TaglioNAL
		var nal [][]byte
		for i := 0; i < len(flusso); i += passo {
			f := min(i+passo, len(flusso))
			tg.Aggiungi(flusso[i:f], func(n []byte) { nal = append(nal, n) })
		}
		tg.Svuota(func(n []byte) { nal = append(nal, n) })
		if len(nal) != 3 || TipoNAL(nal[0]) != 7 || TipoNAL(nal[1]) != 8 || TipoNAL(nal[2]) != 5 ||
			!bytes.Equal(nal[1], []byte{0, 0, 0, 1, 0x68, 3}) || !bytes.Equal(nal[2], []byte{0, 0, 0, 1, 0x65, 4, 5, 6}) {
			t.Fatalf("passo %d: %x", passo, nal)
		}
	}
}
