#!/usr/bin/env bash
# Videodagi hamma oʻlchov, 10 marta navbat bilan (bir "shovqinli" daqiqa bitta oʻlchamning
# hamma natijasini buzmasin): kesh (4 usul × 2^10 … 2^26), Qadam va Royxat, Transpose.
# Ishlatish: ./olchov.sh [yadro]   — yadro raqami lscpu -e dan (standart: 2, P-yadro).
# Natija: natija/kesh.txt, natija/qadam.txt, natija/royxat.txt, natija/transpose.txt, natija/muhit.txt.
# Bu noutbukda ~25 daqiqa.
set -euo pipefail
cd "$(dirname "$0")"
yadro=${1:-2}
pin=()
if command -v taskset > /dev/null; then pin=(taskset -c "$yadro"); fi
mkdir -p natija
muhit() {
	echo "== $1 $(date -Iseconds)"
	echo "loadavg: $(cat /proc/loadavg)"
	echo "yt-queue: $(systemctl --user is-active yt-queue 2> /dev/null || echo yoʻq)"
}
{
	go version
	lscpu | grep 'Model name'
	echo "pin: ${pin[*]:-yoʻq}"
	muhit boshi
} > natija/muhit.txt
: > natija/kesh.txt
: > natija/qadam.txt
: > natija/royxat.txt
: > natija/transpose.txt
for i in $(seq 10); do
	"${pin[@]}" go test -run '^$' -bench 'Ketma|Aralash|Zanjir' -count 1 ./kesh >> natija/kesh.txt
	"${pin[@]}" go test -run '^$' -bench 'Qadam' -count 1 ./kesh >> natija/qadam.txt
	"${pin[@]}" go test -run '^$' -bench 'Royxat' -count 1 ./kesh >> natija/royxat.txt
	"${pin[@]}" go test -run '^$' -bench 'Transpose' -count 1 . >> natija/transpose.txt
	muhit "$i-aylana" >> natija/muhit.txt
done
go run ./jadval -cpu "$yadro" -tarqoq < natija/kesh.txt
