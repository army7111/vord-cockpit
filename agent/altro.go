//go:build !windows

package main

import (
	"errors"
	"os/exec"
	"time"
)

// Fuori da Windows l'agent non funziona: qui ci sono solo le funzioni vuote per compilare e provare il resto.

var errSoloWindows = errors.New("Vord Cockpit gira solo su Windows")

func preparaSchermo() (int, int, int, int, error) { return 0, 0, 0, 0, errSoloWindows }
func chiudiSchermo()                              {}
func nascondiFinestra(*exec.Cmd)                  {}
func cartellaDCS() (string, error)                { return "", errSoloWindows }
func dcsAperto() bool                             { return false }
func avvioDCS() time.Time                         { return time.Time{} }
func suChiusura(f func())                         {}

var exeVideo []byte
