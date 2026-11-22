//go:build windows

package main

import (
	"sync"

	"golang.org/x/sys/windows"
)

var (
	procSetConsoleCtrlHandler = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetConsoleCtrlHandler")
	chiusuraUna               sync.Once
	gestoreChiusura           uintptr
)

// suChiusura: f quando si chiude la finestra, si preme Ctrl+C o Windows si spegne (Windows aspetta circa 5 secondi)
func suChiusura(f func()) {
	gestoreChiusura = windows.NewCallback(func(tipo uint32) uintptr {
		chiusuraUna.Do(f)
		return 1
	})
	procSetConsoleCtrlHandler.Call(gestoreChiusura, 1)
}
