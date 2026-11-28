#!/usr/bin/env bash
# Compila l'agent per Windows con dentro vord-video.exe (prima Rust, poi Go).
# Uso: tools/compila-agent.sh [uscita.exe]     (predefinito: dist/VordCockpit.exe)
set -euo pipefail
cd "$(dirname "$0")/.."
OUT=${1:-dist/VordCockpit.exe}
export PATH=$HOME/.cargo/bin:$PATH
( cd video && cargo xwin build --release --target x86_64-pc-windows-msvc -q )
cp video/target/x86_64-pc-windows-msvc/release/vord-video.exe agent/vord-video.exe
mkdir -p "$(dirname "$OUT")"
GOOS=windows GOARCH=amd64 go build -trimpath -o "$OUT" ./agent
ls -l "$OUT" | awk '{print $5, $9}'
