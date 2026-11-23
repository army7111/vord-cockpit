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
	m := monitorSetup(pp, 2560, 1440)
	if !strings.Contains(m, "LEFT_MFCD = { x = 0, y = 1440, width = 950, height = 950 }") ||
		!strings.Contains(m, "RIGHT_MFCD = { x = 960, y = 1440") || !strings.Contains(m, "width = 2560, height = 1440") {
		t.Fatalf("MonitorSetup:\n%s", m)
	}
}

func TestArgomentiFfmpeg(t *testing.T) {
	a := argomentiFfmpeg(codNVENC, 0, 2, 0, 0, 1910, 950, 60)
	j := strings.Join(a, " ")
	if !strings.Contains(j, "ddagrab=output_idx=2:framerate=60:video_size=1910x950:offset_x=0:offset_y=0:draw_mouse=0") ||
		!strings.Contains(j, "h264_nvenc") || !strings.Contains(j, "d3d11va=vord:0") || a[len(a)-1] != "-" {
		t.Fatalf("argomenti: %s", j)
	}
	x := strings.Join(argomentiFfmpeg(codX264, 0, 2, 0, 0, 1910, 950, 60), " ")
	if !strings.Contains(x, "hwdownload,format=bgra,format=yuv420p") || !strings.Contains(x, "libx264") {
		t.Fatalf("argomenti x264: %s", x)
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
