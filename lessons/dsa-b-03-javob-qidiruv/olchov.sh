#!/usr/bin/env bash
# DSA-B.03 oʻlchovlari (README "Oʻlchovlar"). Papka ildizidan: bash olchov.sh [yadro] [papka]
# 10 aylanish, har birida hamma oʻlchov bir martadan, navbat bilan (interleaved): render navbati kabi
# fon yuklamasi hamma variantga teng tushadi. Bitta P-yadroga bogʻlanadi; sibling yadrodagi band
# jarayonlar har aylanishda yoziladi.
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
export PATH="$PATH:$(go env GOPATH)/bin"
CPU=${1:-2}
OUT=${2:-natija}
ROUNDS=${ROUNDS:-10}
mkdir -p "$OUT"
bin=$(mktemp -d)
go test -c -o "$bin/bench.test" .
sib=$(cat /sys/devices/system/cpu/cpu$CPU/topology/thread_siblings_list)
other=$(echo "$sib" | tr ',-' '\n\n' | grep -vx "$CPU" | head -1 || true)

{
	echo "sana: $(date -Iseconds)"
	go version
	lscpu | grep 'Model name'
	echo "bogʻlash: taskset -c $CPU (P-yadro; sibling $sib)"
	echo "benchstat: $(go version -m "$(command -v benchstat)" | awk '$1=="mod"{print $2, $3}')"
	echo "yt-queue: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)"
	echo "loadavg oldin: $(cat /proc/loadavg)"
} > "$OUT/muhit.txt"

: > "$OUT/koko.txt"
for r in $(seq 1 "$ROUNDS"); do
	echo "aylanish $r: $(date +%T) loadavg $(cat /proc/loadavg); cpu$other (sibling)da: $(ps -eo psr=,pcpu=,comm= | awk -v c="$other" '$1==c && $2>5 {printf "%s %s%% ", $3, $2}')" >> "$OUT/muhit.txt"
	for bench in KokoM KokoN Hook; do
		taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "^Benchmark$bench\$" -test.benchtime 0.5s -test.count 1 >> "$OUT/koko.txt"
	done
done
echo "loadavg keyin: $(cat /proc/loadavg)" >> "$OUT/muhit.txt"
echo "yt-queue keyin: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)" >> "$OUT/muhit.txt"
grep -E '^(goos|goarch|pkg|cpu)|^BenchmarkKokoM/' "$OUT/koko.txt" > "$OUT/kokom.txt"
benchstat -col /impl -row /m "$OUT/kokom.txt" > "$OUT/benchstat-kokom.txt"
benchstat "$OUT/koko.txt" > "$OUT/benchstat-hammasi.txt"
rm -rf "$bin"
