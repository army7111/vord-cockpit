package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Aggiornamento automatico (scelte dell'utente del 23/11): all'avvio l'agent guarda l'ultima Release di GitHub; se
// è più nuova scarica VordCockpit.exe, ne controlla l'impronta (SHA256SUMS della stessa Release), si sostituisce e si
// riavvia da solo, senza domande. vord-video.exe è dentro l'agent e arriva con lui; il driver del monitor virtuale
// non passa di qui (installer).

const (
	repoGitHub    = "army7111/vord-cockpit"
	nomeExe       = "VordCockpit.exe"
	nomeImpronte  = "SHA256SUMS"
	maxScaricato  = 64 << 20
	attesaGitHub  = 8 * time.Second
	envNoAggiorna = "VORD_NIENTE_AGGIORNAMENTI"
)

// numeriVersione: «v0.3.1» o «0.3.1» → [0 3 1]; nil se non è una versione
func numeriVersione(s string) []int {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	if s == "" {
		return nil
	}
	var out []int
	for _, p := range strings.Split(s, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil
		}
		out = append(out, n)
	}
	return out
}

// piuNuova: a è più nuova di b?
func piuNuova(a, b string) bool {
	x, y := numeriVersione(a), numeriVersione(b)
	if x == nil || y == nil {
		return false
	}
	for i := 0; i < max(len(x), len(y)); i++ {
		var p, q int
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		if p != q {
			return p > q
		}
	}
	return false
}

// improntaDi: l'impronta del file «nome» in un SHA256SUMS («<hex>  nome» per riga)
func improntaDi(sums []byte, nome string) string {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == nome && len(f[0]) == 64 {
			return strings.ToLower(f[0])
		}
	}
	return ""
}

type releaseGitHub struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Nome string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

func scarica(c *http.Client, url string) ([]byte, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "VordCockpit/"+versione)
	r, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("%s: %s", url, r.Status)
	}
	return io.ReadAll(io.LimitReader(r.Body, maxScaricato))
}

// aggiornaSeServe: true se ha avviato la versione nuova (allora questa deve uscire subito)
func aggiornaSeServe() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	os.Remove(exe + ".vecchio") // resto dell'aggiornamento precedente
	if os.Getenv(envNoAggiorna) != "" {
		return false
	}
	c := &http.Client{Timeout: attesaGitHub}
	b, err := scarica(c, "https://api.github.com/repos/"+repoGitHub+"/releases/latest")
	if err != nil {
		log.Printf("aggiornamento: GitHub non risponde (%v), continuo con la %s", err, versione)
		return false
	}
	var rel releaseGitHub
	if json.Unmarshal(b, &rel) != nil || !piuNuova(rel.Tag, versione) {
		return false
	}
	urls := map[string]string{}
	for _, a := range rel.Assets {
		urls[a.Nome] = a.URL
	}
	if urls[nomeExe] == "" || urls[nomeImpronte] == "" {
		log.Printf("aggiornamento: la Release %s non ha %s e %s", rel.Tag, nomeExe, nomeImpronte)
		return false
	}
	log.Printf("aggiornamento: c'è la %s (questa è la %s), scarico…", rel.Tag, versione)
	c.Timeout = 3 * time.Minute
	sums, err := scarica(c, urls[nomeImpronte])
	if err != nil {
		log.Printf("aggiornamento: %v", err)
		return false
	}
	nuovo, err := scarica(c, urls[nomeExe])
	if err != nil {
		log.Printf("aggiornamento: %v", err)
		return false
	}
	h := sha256.Sum256(nuovo)
	if atteso := improntaDi(sums, nomeExe); atteso == "" || atteso != hex.EncodeToString(h[:]) {
		log.Printf("aggiornamento: impronta sbagliata, scarto il file scaricato")
		return false
	}
	// Windows lascia rinominare l'exe che gira: il vecchio diventa .vecchio, il nuovo prende il suo posto
	tmp := exe + ".nuovo"
	if err := os.WriteFile(tmp, nuovo, 0o755); err != nil {
		log.Printf("aggiornamento: %v", err)
		return false
	}
	if err := os.Rename(exe, exe+".vecchio"); err != nil {
		os.Remove(tmp)
		log.Printf("aggiornamento: %v", err)
		return false
	}
	if err := os.Rename(tmp, exe); err != nil {
		os.Rename(exe+".vecchio", exe)
		log.Printf("aggiornamento: %v", err)
		return false
	}
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Dir = filepath.Dir(exe)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		os.Rename(exe, tmp)
		os.Rename(exe+".vecchio", exe)
		log.Printf("aggiornamento: la versione nuova non parte (%v), resto sulla %s", err, versione)
		return false
	}
	log.Printf("aggiornamento: %s installata, riparto", rel.Tag)
	return true
}
