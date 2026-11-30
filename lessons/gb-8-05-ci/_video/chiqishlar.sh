#!/usr/bin/env bash
# Videodagi hamma chiqishni qayta yaratadi (GB-8.05) → _video/chiqishlar.txt.
# Bosqichlar (har biri papkaning vaqtinchalik nusxasida, ci_test.go'siz: u vazifaning tekshiruvi, videodan keyin):
#   pr1   — jamoadoshning PR'i: `requests int64`, `s.requests++` (data race)
#   pr2   — atomic.Int64, lekin Requests qiymat receiver'i bilan (go vet copylocks)
#   final — papkadagi kod (pointer receiver)
#   vuln  — final + go.mod'da `go 1.27.3` (GO-2026-6859); vuln-fix — yana final (`go 1.27`)
# Talab: Docker, internet (go.dev/dl, vuln.go.dev), shu papkadagi compose Postgres'i (hook uchun).
set -u
cd "$(dirname "$0")/.."
lab=$PWD
out=$lab/_video/chiqishlar.txt
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
: >"$out"

stage() { # stage NOM → vaqtinchalik nusxa yoʻli
	local d
	d=$(mktemp -d)/bozor
	rsync -a --exclude _video --exclude solution --exclude README.md --exclude TASK.md --exclude ci_test.go "$lab/" "$d/"
	case $1 in
	pr1 | pr2) cp -r "$lab/_video/$1/." "$d/" ;;
	vuln) sed -i 's/^go 1.27$/go 1.27.3/' "$d/go.mod" ;;
	esac
	echo "$d"
}
say() { printf '\n### %s\n' "$*" | tee -a "$out"; }
run() { printf '$ %s\n' "$*" >>"$out"; (eval "$@") >>"$out" 2>&1; echo "[kod $?]" >>"$out"; }

docker compose up -d --wait db >/dev/null 2>&1

d=$(stage pr1)
say "hook: jamoadoshning laptop'i (pr1)"
(cd "$d" && run go test ./...)
say "race-cgo: -race shu kompyuterda (gcc yoʻq)"
(cd "$d" && run go test -race ./cmd/api && run CGO_ENABLED=1 go test -race ./cmd/api)
say "run1: pr1"
(cd "$d" && run ./ci-yerel.sh)

d=$(stage pr2)
say "run2: pr2"
(cd "$d" && run ./ci-yerel.sh test)

d=$(stage final)
say "run3: final"
(cd "$d" && run "grep -n 'Requests()' cmd/api/stats.go" && run ./ci-yerel.sh)

d=$(stage vuln)
say "vuln: go 1.27.3"
(cd "$d" && run grep -n '^go ' go.mod && run ./ci-yerel.sh test)

d=$(stage final)
say "vuln-fix: go 1.27 (final)"
(cd "$d" && run grep -n '^go ' go.mod && run ./ci-yerel.sh test)

d=$(stage final)
say "xato: gofmt -l chiqish kodi"
(cd "$d" && sed -i 's/^\t\ts.requests.Add(1)$/  s.requests.Add(1)/' cmd/api/stats.go && run 'gofmt -l .; echo $?' && run 'test -z "$(gofmt -l .)"; echo $?' && run "grep -n 'gofmt -l' .github/workflows/ci.yml")

docker compose down -v >/dev/null 2>&1
echo "tayyor: $out"
