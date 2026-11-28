#!/usr/bin/env bash
# Costruisce l'installer VordCockpitSetup.exe (NSIS) con l'agent già compilato.
# Uso: tools/installer.sh agent.exe uscita.exe      (makensis: apt install nsis)
set -euo pipefail
cd "$(dirname "$0")/.."
EXE=$(realpath "${1:?serve agent.exe}")
OUT=$(realpath -m "${2:?serve il nome del setup}")
v=$(sed -n 's/^const versione = "\(.*\)"/\1/p' agent/main.go)
S=dist/setup; rm -rf "$S"; mkdir -p "$S"
cp "$EXE" "$S/VordCockpit.exe"
# PowerShell 5.1 legge gli script senza BOM come ANSI: BOM UTF-8 e a capo di Windows
for f in installa.ps1 disinstalla.ps1; do
  { printf '\xef\xbb\xbf'; sed 's/$/\r/' "installer/$f"; } > "$S/$f"
done
makensis -V2 -DVERSIONE="$v" -DUSCITA="$OUT" installer/VordCockpit.nsi
ls -l "$OUT" | awk '{print $5, $9}'
