package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func contaTastiF14(t *testing.T, p *profilo) map[string]int {
	t.Helper()
	ix, err := indiceComandi(p.Pannelli)
	if err != nil {
		t.Fatal(err)
	}
	n := map[string]int{}
	for k := range ix {
		n[k[:strings.Index(k, "/")]]++
	}
	return n
}

func TestF14(t *testing.T) {
	pp, err := caricaProfili()
	if err != nil {
		t.Fatal(err)
	}
	b, bu := pp["F-14B"], pp["F-14BU"]
	if b == nil || bu == nil {
		t.Fatal("mancano F-14B o F-14BU")
	}
	for _, c := range []struct {
		p       *profilo
		schermi []string
		tasti   map[string]int
	}{
		{b, []string{"F14_VDI", "F14_HSD", "F14_TID", "F14_DDD", "F14_ECMD"},
			map[string]int{"VDI": 10, "HSD": 14, "TID": 18, "DDD": 27, "CAP": 28, "ECMD": 5}},
		{bu, []string{"F14_VDI", "F14_HSD", "F14_DDD", "F14_CDNU", "F14_ECMD"},
			map[string]int{"VDI": 8, "HSD": 14, "PTID": 29, "DDD": 27, "CAP": 28, "CDNU": 71, "ECMD": 5}},
	} {
		s, w, h := c.p.disposizione()
		if w > 1910 || h > 520 || len(s) != len(c.schermi) {
			t.Fatalf("%s: disposizione %v %d %d", c.p.Aereo, s, w, h)
		}
		for i, n := range c.schermi {
			if s[i].Nome != n {
				t.Fatalf("%s: schermo %d = %s, atteso %s", c.p.Aereo, i, s[i].Nome, n)
			}
		}
		got := contaTastiF14(t, c.p)
		for k, v := range c.tasti {
			if got[k] != v {
				t.Fatalf("%s: tasti per pannello %v, atteso %v", c.p.Aereo, got, c.tasti)
			}
		}
		// ogni pannello con schermo punta a uno schermo del profilo; id dei tasti unici
		var pann []struct {
			Nome    string
			Schermo *string
			Tasti   []struct{ ID string }
		}
		if err := json.Unmarshal(c.p.Pannelli, &pann); err != nil {
			t.Fatal(err)
		}
		for _, p := range pann {
			if p.Schermo != nil {
				ok := false
				for _, n := range c.schermi {
					ok = ok || n == *p.Schermo
				}
				if !ok {
					t.Fatalf("%s/%s: schermo %s non nel profilo", c.p.Aereo, p.Nome, *p.Schermo)
				}
			}
			visti := map[string]bool{}
			for _, k := range p.Tasti {
				if visti[k.ID] {
					t.Fatalf("%s/%s: id doppio %s", c.p.Aereo, p.Nome, k.ID)
				}
				visti[k.ID] = true
			}
		}
	}
	// numeri verificati contro F14_clickabledata/command_defs/devices (device: HSD 41, VDI 42, TID 43, ECMD 44,
	// RADAR 39, CAP 24, CDNU 81)
	for _, c := range []struct {
		p      *profilo
		pan, k string
		giu    bool
		atteso string
	}{
		{b, "TID", "NON_ATTK", true, "43 3114 1\n"},
		{b, "TID", "NON_ATTK", false, "43 3114 0\n"},
		{b, "TID", "RANGE_DX", true, "R 43 3113 2006 0.5 -1 1 1\n"},
		{b, "VDI", "PWR_SX", true, "R 42 3214 1010 1 0 1 -1\n"},
		{b, "HSD", "HDG_DX", true, "41 3241 0.0582\n"},
		{b, "HSD", "CRS_SX", true, "41 3242 -0.0582\n"},
		{b, "HSD", "TEST", true, "41 3243 1\n"},
		{b, "DDD", "R200", true, "39 3455 1\n"},
		{b, "DDD", "PDSTT", true, "39 3463 1\n"},
		{b, "CAP", "ENT", true, "24 3534 1\n"},
		{b, "CAP", "B1", true, "24 3518 1\n"},
		{b, "CAP", "BRG0", true, "24 3535 1\n"},
		{bu, "CDNU", "A", true, "81 3011 1\n"},
		{bu, "CDNU", "LSK5", true, "81 3064 1\n"},
		{bu, "PTID", "PB1", true, "43 3896 1\n"},
		{bu, "PTID", "PB20", true, "43 3915 1\n"},
		{bu, "PTID", "MODE_DX", true, "R 43 3895 773 0.33333 0 1 1\n"},
	} {
		ix, _ := indiceComandi(c.p.Pannelli)
		if r := comandoDCS(ix, c.pan, c.k, c.giu); r != c.atteso {
			t.Errorf("%s %s/%s giu=%v: %q, atteso %q", c.p.Aereo, c.pan, c.k, c.giu, r, c.atteso)
		}
	}
}
