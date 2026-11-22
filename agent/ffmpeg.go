package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os/exec"
	"strings"
	"time"
)

// Il video lo fa ffmpeg: ddagrab cattura il rettangolo degli schermi dal monitor virtuale (Desktop Duplication,
// resta sulla scheda video) e il codificatore H.264 della scheda lo comprime con il ritardo più basso possibile.
// L'uscita è H.264 «annex B» su stdout.

type codificatore int

const (
	codNVENC codificatore = iota // NVIDIA
	codAMF                       // AMD
	codQSV                       // Intel
	codX264                      // sul processore, se nessuna scheda va
)

var nomiCodificatori = map[codificatore]string{codNVENC: "h264_nvenc", codAMF: "h264_amf", codQSV: "h264_qsv", codX264: "libx264"}

const bitrateVideo = "12M"

// argomentiFfmpeg: adattatore e uscita DXGI del monitor virtuale, rettangolo da catturare, fotogrammi al secondo
func argomentiFfmpeg(c codificatore, adattatore, uscita, x, y, w, h, fps int) []string {
	grab := fmt.Sprintf("ddagrab=output_idx=%d:framerate=%d:video_size=%dx%d:offset_x=%d:offset_y=%d:draw_mouse=0",
		uscita, fps, w, h, x, y)
	switch c {
	case codQSV:
		grab += ",hwdownload,format=bgra,format=nv12"
	case codX264:
		grab += ",hwdownload,format=bgra,format=yuv420p"
	}
	a := []string{"-hide_banner", "-loglevel", "warning", "-nostdin",
		"-init_hw_device", fmt.Sprintf("d3d11va=vord:%d", adattatore), "-filter_hw_device", "vord",
		"-filter_complex", grab + "[v]", "-map", "[v]", "-c:v", nomiCodificatori[c]}
	gop := fmt.Sprint(fps * 2) // un fotogramma intero ogni 2 secondi: chi si collega vede subito
	switch c {
	case codNVENC:
		a = append(a, "-preset", "p1", "-tune", "ull", "-zerolatency", "1", "-rc", "cbr", "-b:v", bitrateVideo,
			"-bf", "0", "-g", gop, "-forced-idr", "1", "-profile:v", "high")
	case codAMF:
		a = append(a, "-usage", "ultralowlatency", "-quality", "speed", "-rc", "cbr", "-b:v", bitrateVideo, "-bf", "0", "-g", gop)
	case codQSV:
		a = append(a, "-preset", "veryfast", "-low_power", "1", "-b:v", bitrateVideo, "-bf", "0", "-g", gop, "-async_depth", "1")
	case codX264:
		a = append(a, "-preset", "ultrafast", "-tune", "zerolatency", "-b:v", bitrateVideo, "-bf", "0", "-g", gop)
	}
	return append(a, "-flush_packets", "1", "-f", "h264", "-")
}

// sceltaCodificatore: il primo codificatore che produce davvero un fotogramma da questo monitor
func sceltaCodificatore(ffmpeg string, adattatore, uscita int) (codificatore, error) {
	for _, c := range []codificatore{codNVENC, codAMF, codQSV, codX264} {
		ctx, f := context.WithTimeout(context.Background(), 15*time.Second)
		a := argomentiFfmpeg(c, adattatore, uscita, 0, 0, 640, 480, 30)
		a = append(a[:len(a)-3], "-frames:v", "5", "-f", "null", "-")
		out, err := exec.CommandContext(ctx, ffmpeg, a...).CombinedOutput()
		f()
		if err == nil {
			return c, nil
		}
		log.Printf("video: %s non va: %v %s", nomiCodificatori[c], err, strings.TrimSpace(lastLines(string(out), 3)))
	}
	return 0, fmt.Errorf("nessun codificatore H.264 funziona")
}

func lastLines(s string, n int) string {
	r := strings.Split(strings.TrimSpace(s), "\n")
	if len(r) > n {
		r = r[len(r)-n:]
	}
	return strings.Join(r, " | ")
}

// avviaVideo: ffmpeg finché ctx è vivo; ogni pezzo di uscita va a dati
func avviaVideo(ctx context.Context, ffmpeg string, argomenti []string, dati func([]byte)) error {
	cmd := exec.CommandContext(ctx, ffmpeg, argomenti...)
	nascondiFinestra(cmd)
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
	go func() {
		b, _ := io.ReadAll(errp)
		if s := strings.TrimSpace(string(b)); s != "" {
			log.Printf("ffmpeg: %s", lastLines(s, 5))
		}
	}()
	buf := make([]byte, 64<<10)
	for {
		n, err := out.Read(buf)
		if n > 0 {
			dati(buf[:n])
		}
		if err != nil {
			break
		}
	}
	return cmd.Wait()
}
