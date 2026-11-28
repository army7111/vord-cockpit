package main

import "testing"

func TestF16C(t *testing.T) {
	pp, _ := caricaProfili()
	f := pp["F-16C_50"]
	if f == nil {
		t.Fatal("manca F-16C_50")
	}
	s, w, h := f.disposizione()
	if len(s) != 2 || s[0].Nome != "LEFT_MFCD" || s[1].Nome != "RIGHT_MFCD" || w != 1910 || h != 950 {
		t.Fatalf("disposizione %v %d %d", s, w, h)
	}
	ix, err := indiceComandi(f.Pannelli)
	if err != nil {
		t.Fatal(err)
	}
	n := map[string]int{}
	for k := range ix {
		for i := 0; i < len(k); i++ {
			if k[i] == '/' {
				n[k[:i]]++
				break
			}
		}
	}
	if n["MFD_SX"] != 28 || n["MFD_DX"] != 28 || n["ICP"] != 37 {
		t.Fatalf("tasti per pannello: %v", n)
	}
	casi := []struct {
		p, k   string
		giu    bool
		atteso string
	}{
		{"MFD_SX", "OSB1", true, "24 3001 1\n"},
		{"MFD_SX", "OSB20", true, "24 3020 1\n"},
		{"MFD_DX", "OSB10", true, "25 3010 1\n"},
		{"MFD_DX", "OSB10", false, "25 3010 0\n"},
		{"MFD_SX", "GAIN_SU", true, "24 3021 1\n"},
		{"MFD_DX", "BRT_GIU", false, "25 3028 0\n"},
		{"ICP", "1", true, "17 3003 1\n"},
		{"ICP", "0", true, "17 3002 1\n"},
		{"ICP", "ENTR", true, "17 3016 1\n"},
		{"ICP", "RCL", true, "17 3017 1\n"},
		{"ICP", "COM1", true, "17 3012 1\n"},
		{"ICP", "AG", true, "17 3019 1\n"},
		{"ICP", "DCS_SEQ", true, "17 3033 1\n"},
		{"ICP", "DCS_RTN", true, "17 3032 -1\n"},
		{"ICP", "DCS_RTN", false, "17 3032 0\n"},
		{"ICP", "DCS_DN", true, "17 3035 -1\n"},
		{"ICP", "WARN", true, "17 3029 -1\n"},
		{"ICP", "DRIFT", true, "17 3028 1\n"},
		{"ICP", "SYM_DX", true, "R 17 3022 190 0.1 0 1 1\n"},
	}
	for _, c := range casi {
		if g := comandoDCS(ix, c.p, c.k, c.giu); g != c.atteso {
			t.Errorf("%s/%s %v: %q, atteso %q", c.p, c.k, c.giu, g, c.atteso)
		}
	}
}
