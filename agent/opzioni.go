package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Le opzioni video di DCS (Saved Games\DCS*\Config\options.lua, tabella «graphics») che l'agent cambia mentre gira
// e rimette come erano all'uscita.
var chiaviOpzioni = []string{"width", "height", "multiMonitorSetup", "fullScreen"}

// bloccoGraphics: inizio e fine della tabella ["graphics"] = { ... }
func bloccoGraphics(t string) (int, int, error) {
	i := strings.Index(t, `["graphics"] =`)
	if i < 0 {
		return 0, 0, fmt.Errorf("options.lua senza la tabella graphics")
	}
	a := strings.Index(t[i:], "{")
	if a < 0 {
		return 0, 0, fmt.Errorf("options.lua: graphics senza {")
	}
	a += i
	liv := 0
	for j := a; j < len(t); j++ {
		switch t[j] {
		case '{':
			liv++
		case '}':
			liv--
			if liv == 0 {
				return a, j, nil
			}
		}
	}
	return 0, 0, fmt.Errorf("options.lua: graphics non chiusa")
}

func reChiave(k string) *regexp.Regexp {
	// solo al primo livello della tabella graphics: una tabulazione e la chiave
	return regexp.MustCompile(`(?m)^(\t\t\["` + regexp.QuoteMeta(k) + `"\] = )([^,\n]*)(,)`)
}

// leggiOpzioni: i valori (testo Lua com'è) delle chiavi in graphics
func leggiOpzioni(t string) (map[string]string, error) {
	a, b, err := bloccoGraphics(t)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, k := range chiaviOpzioni {
		if m := reChiave(k).FindStringSubmatch(t[a:b]); m != nil {
			out[k] = m[2]
		}
	}
	return out, nil
}

// scriviOpzioni: il testo con i valori nuovi (testo Lua) nelle chiavi date, solo dentro graphics
func scriviOpzioni(t string, valori map[string]string) (string, error) {
	a, b, err := bloccoGraphics(t)
	if err != nil {
		return "", err
	}
	g := t[a:b]
	for k, v := range valori {
		re := reChiave(k)
		if !re.MatchString(g) {
			return "", fmt.Errorf("options.lua: manca graphics.%s", k)
		}
		g = re.ReplaceAllString(g, "${1}"+strings.ReplaceAll(v, "$", "$$")+"${3}")
	}
	return t[:a] + g + t[b:], nil
}
