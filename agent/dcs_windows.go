//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

// cartellaDCS: la cartella di DCS in Saved Games usata per ultima (quella col options.lua più recente)
func cartellaDCS() (string, error) {
	sg, err := windows.KnownFolderPath(windows.FOLDERID_SavedGames, 0)
	if err != nil {
		return "", err
	}
	tutte, _ := filepath.Glob(filepath.Join(sg, "DCS*", "Config", "options.lua"))
	var meglio string
	var quando time.Time
	for _, f := range tutte {
		if st, err := os.Stat(f); err == nil && st.ModTime().After(quando) {
			meglio, quando = filepath.Dir(filepath.Dir(f)), st.ModTime()
		}
	}
	if meglio == "" {
		return "", fmt.Errorf("nessuna cartella di DCS in %s", sg)
	}
	return meglio, nil
}

func dcsAperto() bool {
	out, _ := powershell(`if (Get-Process DCS -ErrorAction SilentlyContinue) { 'si' }`)
	return strings.Contains(out, "si")
}

// avvioDCS: quando è partito DCS (zero se non è aperto)
func avvioDCS() time.Time {
	out, _ := powershell(`$p = Get-Process DCS -ErrorAction SilentlyContinue | Select-Object -First 1; if ($p) { $p.StartTime.ToString('o') }`)
	t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(out))
	if err != nil {
		return time.Time{}
	}
	return t
}
