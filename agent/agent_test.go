package main

import (
	"strings"
	"testing"
)

const opzioniProva = "options = {\n\t[\"VR\"] = {\n\t\t[\"enable\"] = false,\n\t},\n\t[\"graphics\"] = {\n\t\t[\"aspect\"] = 1.7777777777778,\n" +
	"\t\t[\"fullScreen\"] = false,\n\t\t[\"height\"] = 1440,\n\t\t[\"multiMonitorSetup\"] = \"1camera\",\n" +
	"\t\t[\"width\"] = 2560,\n\t\t[\"sub\"] = {\n\t\t\t[\"width\"] = 7,\n\t\t},\n\t},\n\t[\"misc\"] = {\n\t\t[\"height\"] = 3,\n\t},\n}\n"

func TestOpzioni(t *testing.T) {
	v, err := leggiOpzioni(opzioniProva)
	if err != nil || v["width"] != "2560" || v["height"] != "1440" || v["multiMonitorSetup"] != `"1camera"` || v["fullScreen"] != "false" {
		t.Fatalf("letto %v %v", v, err)
	}
	n, err := scriviOpzioni(opzioniProva, map[string]string{"height": "2520", "multiMonitorSetup": `"VordCockpit"`})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(n, "\t\t[\"height\"] = 2520,") || !strings.Contains(n, `"VordCockpit"`) ||
		!strings.Contains(n, "\t\t[\"height\"] = 3,") || !strings.Contains(n, "\t\t\t[\"width\"] = 7,") {
		t.Fatalf("scritto male:\n%s", n)
	}
	r, _ := scriviOpzioni(n, v)
	if r != opzioniProva {
		t.Fatalf("ripristino diverso:\n%s", r)
	}
}

func TestProfiliEMonitorSetup(t *testing.T) {
	pp, err := caricaProfili()
	if err != nil {
		t.Fatal(err)
	}
	a10 := pp["A-10C_2"]
	if a10 == nil {
		t.Fatal("manca l'A-10C II")
	}
	s, w, h := a10.disposizione()
	if len(s) != 2 || w != 1910 || h != 950 || s[1].X != 960 {
		t.Fatalf("disposizione %v %d %d", s, w, h)
	}
	m := monitorSetup(a10, 2560, 1440)
	if strings.Contains(m, "Shkval") {
		t.Fatalf("MonitorSetup con gli schermi di un altro aereo:\n%s", m)
	}
	if !strings.Contains(m, "LEFT_MFCD = { x = 0, y = 1440, width = 950, height = 950 }") ||
		!strings.Contains(m, "RIGHT_MFCD = { x = 960, y = 1440") || !strings.Contains(m, "width = 2560, height = 1440") {
		t.Fatalf("MonitorSetup:\n%s", m)
	}
}

func TestArgomentiVideo(t *testing.T) {
	j := strings.Join(argomentiVideo(0, 2, 0, 0, 1910, 950, 60), " ")
	if j != "--scheda 0 --uscita 2 --rett 0,0,1910,950 --fps 60 --banda 6000" {
		t.Fatalf("argomenti: %s", j)
	}
}

func TestComandi(t *testing.T) {
	pp, _ := caricaProfili()
	ix, err := indiceComandi(pp["A-10C_2"].Pannelli)
	if err != nil {
		t.Fatal(err)
	}
	casi := []struct {
		p, k   string
		giu    bool
		atteso string
	}{
		{"MFCD_DX", "OSB13", true, "3 3013 1\n"},
		{"MFCD_DX", "OSB13", false, "3 3013 0\n"},
		{"MFCD_SX", "ADJ_GIU", true, "2 3022 1\n"},
		{"MFCD_SX", "ADJ_GIU", false, "2 3023 0\n"},
		{"CDU", "LSK3L", true, "9 3001 1\n"},
		{"CDU", "Z", true, "9 3052 1\n"},
		{"CDU", "NONCE", true, ""},
		{"MFCD_SX", "MAN_DX", true, "R 2 3036 325 0.1 0 0.2 1\n"},
		{"MFCD_DX", "MAN_SX", true, "R 3 3036 351 0.1 0 0.2 -1\n"},
		{"MFCD_SX", "MAN_DX", false, ""},
		{"MFCD_SX", "SYM_SU", false, "2 3035 0\n"},
	}
	for _, c := range casi {
		if g := comandoDCS(ix, c.p, c.k, c.giu); g != c.atteso {
			t.Errorf("%s/%s %v: %q, atteso %q", c.p, c.k, c.giu, g, c.atteso)
		}
	}
}

func TestKa50(t *testing.T) {
	pp, _ := caricaProfili()
	for _, n := range []string{"Ka-50", "Ka-50_3"} {
		ka := pp[n]
		if ka == nil {
			t.Fatalf("manca %s", n)
		}
		s, w, h := ka.disposizione()
		if len(s) != 2 || s[0].Nome != "Shkval" || s[1].Nome != "ABRIS" || w != 1724 || h != 952 {
			t.Fatalf("%s: disposizione %v %d %d", n, s, w, h)
		}
		ix, err := indiceComandi(ka.Pannelli)
		if err != nil {
			t.Fatal(err)
		}
		casi := []struct {
			p, k   string
			giu    bool
			atteso string
		}{
			{"ABRIS", "FSK3", true, "9 3003 1\n"},
			{"ABRIS", "CURS_DX", true, "9 3006 0.04\n"},
			{"ABRIS", "CURS_SX", true, "9 3006 -0.04\n"},
			{"ABRIS", "CURS_SX", false, ""},
			{"ABRIS", "CURS_PREMI", true, "9 3007 1\n"},
			{"ABRIS", "CURS_PREMI", false, "9 3007 0\n"},
			{"ABRIS", "LUCE_DX", true, "R 9 3008 517 0.05 0 1 1\n"},
			{"SHKVAL", "CONTR_SX", true, "R 8 3003 407 0.05 0 1 -1\n"},
			{"PVI", "0", true, "20 3001 1\n"},
			{"PVI", "BRG_RA", true, "20 3025 1\n"},
			{"PVI", "MODO_DX", true, "R 20 3026 324 0.1 0 0.6 1\n"},
		}
		for _, c := range casi {
			if g := comandoDCS(ix, c.p, c.k, c.giu); g != c.atteso {
				t.Errorf("%s %s/%s %v: %q, atteso %q", n, c.p, c.k, c.giu, g, c.atteso)
			}
		}
	}
	m := monitorSetup(pp["Ka-50_3"], 2560, 1440)
	if !strings.Contains(m, "Shkval = { x = 0, y = 1440, width = 1000, height = 750 }") ||
		!strings.Contains(m, "ABRIS = { x = 1010, y = 1440, width = 714, height = 952 }") {
		t.Fatalf("MonitorSetup:\n%s", m)
	}
}

func TestRigaExport(t *testing.T) {
	n, cambiato := conRigaExport("local a=1")
	if !cambiato || !strings.HasSuffix(n, rigaExport+"\n") || !strings.HasPrefix(n, "local a=1\n") {
		t.Fatalf("export: %q", n)
	}
	if _, c := conRigaExport(n); c {
		t.Fatal("riga aggiunta due volte")
	}
}

func TestVersioniEImpronte(t *testing.T) {
	if !piuNuova("v0.3.1", "0.3.0") || piuNuova("v0.3.0", "0.3.0") || piuNuova("v0.2.9", "0.3.0") || !piuNuova("v1.0", "0.9.9") ||
		piuNuova("pippo", "0.1.0") {
		t.Fatal("confronto versioni sbagliato")
	}
	h := strings.Repeat("ab", 32)
	sums := []byte(h + "  VordCockpit.exe\n" + strings.Repeat("cd", 32) + "  VordCockpit.apk\n")
	if improntaDi(sums, "VordCockpit.exe") != h || improntaDi(sums, "altro") != "" {
		t.Fatal("impronta letta male")
	}
}

func TestCH47F(t *testing.T) {
	pp, _ := caricaProfili()
	for _, n := range []string{"CH-47Fbl1"} {
		ch := pp[n]
		if ch == nil {
			t.Fatalf("manca %s", n)
		}
		s, w, h := ch.disposizione()
		if len(s) != 4 || s[0].Nome != "CENTER_MFCD" || s[3].Nome != "RIGHT_CDU" || w > 1910 || h != 622 {
			t.Fatalf("%s: disposizione %v %d %d", n, s, w, h)
		}
		ix, err := indiceComandi(ch.Pannelli)
		if err != nil {
			t.Fatal(err)
		}
		casi := []struct {
			p, k   string
			giu    bool
			atteso string
		}{
			{"MFD_EST", "T1", true, "9 3001 1\n"},
			{"MFD_EST", "R9", true, "9 3016 1\n"},
			{"MFD_EST", "B7", true, "9 3023 1\n"},
			{"MFD_INT", "L1", true, "8 3024 1\n"},
			{"MFD_CENTRO", "L9", false, "7 3032 0\n"},
			{"MFD_EST", "BK LT_SU", true, "9 3040 1\n"},
			{"MFD_EST", "BK LT_SU", false, "9 3042 0\n"},
			{"MFD_INT", "PWR_DX", true, "R 8 3033 902 0.5 0 1 1\n"},
			{"CDU", "A", true, "3 3023 1\n"},
			{"CDU", "Z", true, "3 3048 1\n"},
			{"CDU", "0", true, "3 3010 1\n"},
			{"CDU", "9", true, "3 3019 1\n"},
			{"CDU", "LSK_R6", true, "3 3061 1\n"},
			{"CDU", "STAT", true, "3 3082 1\n"},
			{"CDU", "INT_DX", true, "3 3001 0.1\n"},
			{"CDU", "EST_SX", true, "3 3002 -0.1\n"},
			{"CDU", "INT_PREMI", true, "3 3003 1\n"},
		}
		for _, c := range casi {
			if g := comandoDCS(ix, c.p, c.k, c.giu); g != c.atteso {
				t.Errorf("%s %s/%s %v: %q, atteso %q", n, c.p, c.k, c.giu, g, c.atteso)
			}
		}
		m := monitorSetup(ch, 2560, 1440)
		if strings.Contains(m, "LEFT_MFCD") || strings.Contains(m, "RIGHT_MFCD =") || !strings.Contains(m, "MFCD_PILOT_OUT = {") {
			t.Fatalf("MonitorSetup:\n%s", m)
		}
	}
}

func TestValorePremuto(t *testing.T) {
	ix, _ := indiceComandi([]byte(`[{"nome":"P","tasti":[{"id":"DN","forma":"tasto","dev":17,"cmd":3032,"val":-1}]}]`))
	if g := comandoDCS(ix, "P", "DN", true); g != "17 3032 -1\n" {
		t.Fatalf("premuto: %q", g)
	}
	if g := comandoDCS(ix, "P", "DN", false); g != "17 3032 0\n" {
		t.Fatalf("lasciato: %q", g)
	}
}
