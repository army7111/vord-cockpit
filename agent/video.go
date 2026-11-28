package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Il video lo fa vord-video.exe (Rust, cartella video/ del progetto): cattura il rettangolo degli schermi dal
// monitor virtuale, lo converte e lo codifica in H.264 sulla scheda video. È dentro l'agent (exeVideo) e viene
// scritto accanto a lui all'avvio: così l'aggiornamento automatico, che sostituisce solo VordCockpit.exe, porta
// anche il video nuovo. L'uscita è H.264 «annex B» su stdout; su stdin si mandano i comandi (banda, fps, idr, fine).

// argomentiVideo: adattatore e uscita DXGI del monitor virtuale, rettangolo da catturare, fotogrammi al secondo
func argomentiVideo(adattatore, uscita, x, y, w, h, fps int) []string {
	return []string{"--scheda", fmt.Sprint(adattatore), "--uscita", fmt.Sprint(uscita),
		"--rett", fmt.Sprintf("%d,%d,%d,%d", x, y, w, h), "--fps", fmt.Sprint(fps), "--banda", fmt.Sprint(gradini[0].kbit)}
}

// estraiVideo: vord-video.exe accanto all'agent, riscritto se manca o è diverso da quello dentro l'agent
func estraiVideo() (string, error) {
	if len(exeVideo) == 0 {
		return "", fmt.Errorf("questo agent è stato compilato senza vord-video.exe (usa tools/compila-agent.sh)")
	}
	exe, _ := os.Executable()
	p := filepath.Join(filepath.Dir(exe), "vord-video.exe")
	if b, err := os.ReadFile(p); err == nil && sha256.Sum256(b) == sha256.Sum256(exeVideo) {
		return p, nil
	}
	tmp := p + ".nuovo"
	if err := os.WriteFile(tmp, exeVideo, 0o755); err != nil {
		return "", fmt.Errorf("non riesco a scrivere vord-video.exe: %w", err)
	}
	if err := os.Rename(tmp, p); err != nil {
		os.Remove(tmp)
		return "", fmt.Errorf("non riesco a sostituire vord-video.exe (è ancora aperto?): %w", err)
	}
	log.Printf("video: vord-video.exe aggiornato")
	return p, nil
}

// provaVideo: qualche fotogramma senza tablet, per sapere subito se cattura e codifica vanno e con che codificatore
func provaVideo(exe string, adattatore, uscita int) (string, error) {
	ctx, f := context.WithTimeout(context.Background(), 20*time.Second)
	defer f()
	a := append(argomentiVideo(adattatore, uscita, 0, 0, 640, 480, 30), "--fotogrammi", "5", "--file", "NUL")
	cmd := exec.CommandContext(ctx, exe, a...)
	nascondiFinestra(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("il video non parte: %v %s", err, lastLines(string(out), 3))
	}
	for _, r := range strings.Split(string(out), "\n") {
		if _, nome, ok := strings.Cut(r, "codifica con "); ok {
			return strings.TrimSpace(nome), nil
		}
	}
	return "?", nil
}

func lastLines(s string, n int) string {
	r := strings.Split(strings.TrimSpace(s), "\n")
	if len(r) > n {
		r = r[len(r)-n:]
	}
	return strings.Join(r, " | ")
}

// logStatistiche: le righe di stato ogni 5 s vanno solo nel file (in console coprirebbero il QR)
var logStatistiche = log.New(io.Discard, "", log.Ltime)

// avviaVideo: vord-video finché ctx è vivo; ogni pezzo di uscita va a dati, i comandi vanno su stdin. Alla fine si
// manda «fine» e si aspetta che chiuda con calma; solo dopo 3 secondi si ferma di forza (uccidere il video di colpo
// con DCS in volo ha mandato in errore il driver NVIDIA il 22/11).
func avviaVideo(ctx context.Context, exe string, argomenti []string, comandi <-chan string, dati func([]byte)) error {
	cmd := exec.Command(exe, argomenti...)
	nascondiFinestra(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	errp, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	finito := make(chan struct{})
	go func() {
		for {
			select {
			case <-finito:
				return
			case c := <-comandi:
				io.WriteString(in, c+"\n")
			case <-ctx.Done():
				io.WriteString(in, "fine\n")
				select {
				case <-finito:
				case <-time.After(3 * time.Second):
					log.Printf("video: vord-video non si chiude da solo, lo fermo")
					cmd.Process.Kill()
				}
				return
			}
		}
	}()
	go func() {
		sc := bufio.NewScanner(errp)
		for sc.Scan() {
			r := strings.TrimPrefix(sc.Text(), "vord-video: ")
			if strings.Contains(r, " fps, ") || strings.HasPrefix(r, "chiuso con calma") {
				logStatistiche.Printf("video: %s", r)
			} else {
				log.Printf("video: %s", r)
			}
		}
	}()
	buf := make([]byte, 64<<10)
	for {
		n, err := out.Read(buf)
		if n > 0 && ctx.Err() == nil {
			dati(buf[:n])
		}
		if err != nil {
			break
		}
	}
	err = cmd.Wait()
	close(finito)
	in.Close()
	return err
}
