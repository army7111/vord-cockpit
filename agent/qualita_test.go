package main

import (
	"strings"
	"testing"
	"time"
)

func TestQualitaScendeERisale(t *testing.T) {
	t0 := time.Date(2026, 11, 23, 20, 0, 0, 0, time.UTC)
	r := nuovoRegolatore(t0)
	at := func(s float64) time.Time { return t0.Add(time.Duration(s * float64(time.Second))) }
	lento := 300 * time.Millisecond
	veloce := 20 * time.Millisecond

	// rete lenta: un gradino ogni 2 s, prima la banda, poi i fotogrammi
	attesi := []string{"banda 3000", "banda 1500", "fps 30"}
	sec := 2.0
	for _, a := range attesi {
		c, _ := r.passo(at(sec), lento, false)
		if strings.Join(c, ",") != a {
			t.Fatalf("a %vs: %v, volevo %s", sec, c, a)
		}
		if c2, _ := r.passo(at(sec+1), lento, false); c2 != nil {
			t.Fatalf("dopo 1 s già un altro gradino: %v", c2)
		}
		sec += 2
	}
	if c, _ := r.passo(at(sec), lento, true); c != nil {
		t.Fatalf("sotto l'ultimo gradino: %v", c)
	}
	if r.descrivi() != "1.5 Mbit/s, 30 fps" {
		t.Fatal(r.descrivi())
	}
	calma := sec
	// tranquilli: niente per 10 s, poi su di un gradino ogni 10 s (prima tornano i fotogrammi)
	if c, _ := r.passo(at(calma+9), veloce, false); c != nil {
		t.Fatalf("risalito troppo presto: %v", c)
	}
	attesi = []string{"fps 60", "banda 3000", "banda 6000"}
	for i, a := range attesi {
		c, _ := r.passo(at(calma+10*float64(i+1)), veloce, false)
		if strings.Join(c, ",") != a {
			t.Fatalf("risalita %d: %v, volevo %s", i, c, a)
		}
	}
	if c, _ := r.passo(at(calma+60), veloce, false); c != nil || r.livello != 0 {
		t.Fatalf("sopra il primo gradino: %v", c)
	}
}

func TestQualitaSaltoFaScendere(t *testing.T) {
	t0 := time.Now()
	r := nuovoRegolatore(t0)
	c, perche := r.passo(t0.Add(3*time.Second), 10*time.Millisecond, true)
	if strings.Join(c, ",") != "banda 3000" || !strings.Contains(perche, "rete lenta") {
		t.Fatalf("%v %q", c, perche)
	}
	// un altro intoppo fa scendere ancora e fa ripartire i 10 s di calma
	if c, _ := r.passo(t0.Add(10*time.Second), 200*time.Millisecond, false); strings.Join(c, ",") != "banda 1500" {
		t.Fatalf("%v", c)
	}
	if c, _ := r.passo(t0.Add(15*time.Second), 0, false); c != nil {
		t.Fatalf("la calma doveva ripartire: %v", c)
	}
	if c, _ := r.passo(t0.Add(20*time.Second), 0, false); strings.Join(c, ",") != "banda 3000" {
		t.Fatalf("%v", c)
	}
}
