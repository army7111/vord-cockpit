//go:build windows

package main

import _ "embed"

// vord-video.exe compilato da video/ (tools/compila-agent.sh lo copia qui prima di compilare l'agent)
//
//go:embed vord-video.exe
var exeVideo []byte
