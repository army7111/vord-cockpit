package main

import "testing"

func TestFA18C(t *testing.T) {
	pp, _ := caricaProfili()
	h := pp["FA-18C_hornet"]
	if h == nil {
		t.Fatal("manca FA-18C_hornet")
	}
	s, w, hh := h.disposizione()
	if len(s) != 3 || s[0].Nome != "LEFT_MFCD" || s[1].Nome != "CENTER_MFCD" || s[2].Nome != "RIGHT_MFCD" || w > 1910 || hh != 630 {
		t.Fatalf("disposizione %v %d %d", s, w, hh)
	}
	ix, err := indiceComandi(h.Pannelli)
	if err != nil {
		t.Fatal(err)
	}
	n := map[string]int{}
	for k := range ix {
		for i := range k {
			if k[i] == '/' {
				n[k[:i]]++
				break
			}
		}
	}
	for p, atteso := range map[string]int{"DDI_SX": 26, "DDI_DX": 26, "AMPCD": 30, "UFC": 38} {
		if n[p] != atteso {
			t.Errorf("%s: %d tasti, attesi %d", p, n[p], atteso)
		}
	}
	casi := []struct {
		p, k   string
		giu    bool
		atteso string
	}{
		{"DDI_SX", "PB1", true, "35 3011 1\n"},
		{"DDI_SX", "PB20", false, "35 3030 0\n"},
		{"DDI_DX", "PB13", true, "36 3023 1\n"},
		{"DDI_SX", "NDO_DX", true, "R 35 3001 51 0.1 0 0.2 1\n"},
		{"DDI_DX", "BRT_SX", true, "R 36 3002 77 0.1 0 1 -1\n"},
		{"DDI_DX", "CONT_DX", true, "R 36 3003 78 0.1 0 1 1\n"},
		{"AMPCD", "PB5", true, "37 3015 1\n"},
		{"AMPCD", "GAIN_SU", true, "37 3008 1\n"},
		{"AMPCD", "SYM_GIU", true, "37 3005 -1\n"},
		{"AMPCD", "NGT", true, "37 3003 -1\n"},
		{"AMPCD", "CONT_GIU", true, "37 3007 -1\n"},
		{"AMPCD", "GAIN_GIU", true, "37 3009 -1\n"},
		{"AMPCD", "CONT_SU", false, "37 3006 0\n"},
		{"AMPCD", "SYM_GIU", false, "37 3005 0\n"},
		{"AMPCD", "DAY", true, "37 3002 1\n"},
		{"AMPCD", "BRT_DX", true, "R 37 3001 203 0.1 0 1 1\n"},
		{"UFC", "A/P", true, "25 3001 1\n"},
		{"UFC", "ON/OFF", true, "25 3007 1\n"},
		{"UFC", "OS5", true, "25 3014 1\n"},
		{"UFC", "1", true, "25 3019 1\n"},
		{"UFC", "0", true, "25 3018 1\n"},
		{"UFC", "9", true, "25 3027 1\n"},
		{"UFC", "CLR", true, "25 3028 1\n"},
		{"UFC", "ENT", true, "25 3029 1\n"},
		{"UFC", "EMCON", true, "25 3017 1\n"},
		{"UFC", "VOL1_DX", true, "R 25 3030 108 0.1 0 1 1\n"},
		{"UFC", "VOL2_SX", true, "R 25 3031 123 0.1 0 1 -1\n"},
		{"UFC", "CH1_DX", true, "25 3033 0.2\n"},
		{"UFC", "CH2_SX", true, "25 3034 -0.2\n"},
		{"UFC", "PULL1", true, "25 3008 1\n"},
		{"UFC", "PULL2", false, "25 3009 0\n"},
		{"UFC", "BRT_DX", true, "R 25 3032 109 0.1 0 1 1\n"},
	}
	for _, c := range casi {
		if g := comandoDCS(ix, c.p, c.k, c.giu); g != c.atteso {
			t.Errorf("%s/%s %v: %q, atteso %q", c.p, c.k, c.giu, g, c.atteso)
		}
	}
}
