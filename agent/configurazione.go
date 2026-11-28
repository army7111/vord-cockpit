package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/skip2/go-qrcode"

	"vord-cockpit/proto"
)

// configurazione: quello che l'agent ricorda fra un avvio e l'altro (%APPDATA%\VordCockpit\config.json)
type configurazione struct {
	ID    string `json:"id"`
	Token string `json:"token"`
	// opzioni video di DCS com'erano prima dell'agent (vuoto = l'agent non le ha toccate)
	OpzioniPrima map[string]string `json:"opzioni_prima,omitempty"`
	FileOpzioni  string            `json:"file_opzioni,omitempty"`
	// l'ultimo aereo volato: il MonitorSetup di DCS ha solo i suoi schermi
	Aereo string `json:"aereo,omitempty"`

	percorso string
}

func cartellaAgent() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "VordCockpit")
}

func casuale(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func caricaConfigurazione() (*configurazione, error) {
	dir := cartellaAgent()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	c := &configurazione{percorso: filepath.Join(dir, "config.json")}
	if b, err := os.ReadFile(c.percorso); err == nil {
		if err := json.Unmarshal(b, c); err != nil {
			return nil, fmt.Errorf("%s rovinato: %w", c.percorso, err)
		}
	}
	if c.ID == "" || c.Token == "" {
		c.ID, c.Token = casuale(4), casuale(16)
		if err := c.salva(); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (c *configurazione) salva() error {
	b, _ := json.MarshalIndent(c, "", "  ")
	tmp := c.percorso + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, c.percorso)
}

// indirizziLocali: gli IPv4 privati del PC (Wi-Fi di casa, cavo USB del tablet)
func indirizziLocali() []string {
	var out []string
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		ad, _ := i.Addrs()
		for _, a := range ad {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
				out = append(out, n.IP.String())
			}
		}
	}
	return out
}

// qrAbbinamento: il QR da inquadrare col tablet, disegnato nella console con i mezzi blocchi
func qrAbbinamento(c *configurazione) (string, string, error) {
	b, _ := json.Marshal(proto.Abbinamento{Vord: 1, ID: c.ID, Nome: nomePC(), IP: indirizziLocali(), Porta: proto.Porta, Token: c.Token})
	q, err := qrConsole(string(b))
	return q, string(b), err
}

// linkApp: l'APK dell'ultima Release, da aprire col tablet che non ha ancora l'app
const linkApp = "https://github.com/" + repoGitHub + "/releases/latest/download/VordCockpit.apk"

// qrConsole: un testo come QR per la console (sfondo scuro), due righe di moduli per riga di testo
func qrConsole(testo string) (string, error) {
	q, err := qrcode.New(testo, qrcode.Low)
	if err != nil {
		return "", err
	}
	q.DisableBorder = false
	m := q.Bitmap()
	var sb strings.Builder
	for y := 0; y < len(m); y += 2 {
		for x := 0; x < len(m[y]); x++ {
			su := m[y][x]
			giu := y+1 < len(m) && m[y+1][x]
			// sfondo scuro della console: i moduli neri del QR si disegnano come spazi, i bianchi pieni
			switch {
			case !su && !giu:
				sb.WriteRune('█')
			case !su && giu:
				sb.WriteRune('▀')
			case su && !giu:
				sb.WriteRune('▄')
			default:
				sb.WriteRune(' ')
			}
		}
		sb.WriteRune('\n')
	}
	return sb.String(), nil
}
