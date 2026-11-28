#!/usr/bin/env bash
# Rilascio di Vord Cockpit su GitHub (army7111/vord-cockpit): un commit pubblico a nome Army7111 e una Release con
# VordCockpitSetup.exe (installer), VordCockpit.exe, VordCockpit.apk e SHA256SUMS. Da quella Release si aggiornano da soli agent e app.
# Uso: tools/rilascia.sh note.md      (note.md = testo della Release)
# Solo quando si chiude un passo provato (scelta dell'utente: commit pubblici «con criterio»).
set -euo pipefail
cd "$(dirname "$0")/.."
NOTE=${1:?serve il file con le note della Release}
TOKEN_FILE=$HOME/.config/lab711/github-vord-cockpit.token
PUB=$HOME/lavoro/vord-cockpit-github
REPO=army7111/vord-cockpit

v=$(sed -n 's/^const versione = "\(.*\)"/\1/p' agent/main.go)
va=$(cut -d' ' -f2 android/VERSION)
[ "$v" = "$va" ] || { echo "versioni diverse: agent $v, app $va"; exit 1; }
[ -z "$(git status --porcelain)" ] || { echo "ci sono modifiche non salvate"; exit 1; }
git fetch -q origin && [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "main non è su Forgejo"; exit 1; }
[ -s "$TOKEN_FILE" ] || { echo "manca il token in $TOKEN_FILE"; exit 1; }
TOKEN=$(cat "$TOKEN_FILE")
api() { curl -fsS -H "Authorization: Bearer $TOKEN" -H "Accept: application/vnd.github+json" -H "X-GitHub-Api-Version: 2022-11-28" "$@"; }
if api "https://api.github.com/repos/$REPO/releases/tags/v$v" >/dev/null 2>&1; then echo "la Release v$v c'è già"; exit 1; fi

echo "== prove e compilazione v$v"
go test ./... >/dev/null
D=dist/v$v; rm -rf "$D"; mkdir -p "$D"
tools/compila-agent.sh "$D/VordCockpit.exe"
tools/installer.sh "$D/VordCockpit.exe" "$D/VordCockpitSetup.exe"
android/build.sh >/dev/null
cp "android/dist/VordCockpit-$v.apk" "$D/VordCockpit.apk"
(cd "$D" && sha256sum VordCockpitSetup.exe VordCockpit.exe VordCockpit.apk > SHA256SUMS && cat SHA256SUMS)

echo "== codice su GitHub"
( cd "$PUB" && git pull -q --ff-only origin main && git ls-files -z | xargs -0 rm -f )
git archive HEAD | tar -x -C "$PUB"
( cd "$PUB" && git add -A && git -c user.name=Army7111 -c user.email=army711live@gmail.com commit -q -m "Vord Cockpit $v" -m "$(head -c 2000 "$NOTE")" && git push -q origin main )
commit=$(git -C "$PUB" rev-parse HEAD)

echo "== Release v$v"
body=$(python3 -c 'import json,sys; print(json.dumps({"tag_name": "v"+sys.argv[1], "target_commitish": sys.argv[2], "name": "Vord Cockpit "+sys.argv[1], "body": open(sys.argv[3]).read()}))' "$v" "$commit" "$NOTE")
rel=$(api -X POST "https://api.github.com/repos/$REPO/releases" -d "$body")
id=$(echo "$rel" | python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')
for f in VordCockpitSetup.exe VordCockpit.exe VordCockpit.apk SHA256SUMS; do
  api -X POST -H "Content-Type: application/octet-stream" --data-binary @"$D/$f" \
    "https://uploads.github.com/repos/$REPO/releases/$id/assets?name=$f" >/dev/null
  echo "  caricato $f"
done
echo "== fatto: https://github.com/$REPO/releases/tag/v$v"
