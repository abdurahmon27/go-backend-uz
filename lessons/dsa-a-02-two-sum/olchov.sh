#!/usr/bin/env bash
# DSA-A.02 oʻlchovlari: 10 aylanish, har birida har benchmark bir martadan (-count 1),
# navbat bilan — bitta shovqinli daqiqa bitta variantning hamma natijasini buzmasin.
# Ishlatish: ./olchov.sh [yadro]   (standart: 1 — P-yadro; lscpu -e bilan tekshiring)
# Natija: natija/bench.txt, natija/old.txt, natija/new.txt, natija/olik.txt, natija/muhit.txt
set -euo pipefail
cd "$(dirname "$0")"
yadro=${1:-1}
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
pin=(taskset -c "$yadro")

# old.txt: _video/literal — twoSum hali map[int]int{} bilan (hajm maslahatisiz).

{
	echo "sana: $(date -Iseconds)"
	go version
	lscpu | grep 'Model name'
	echo "yadro: taskset -c $yadro"
	echo "loadavg oldin: $(cat /proc/loadavg)"
	echo "yt-queue: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)"
	echo "benchstat: golang.org/x/perf v0.0.0-20261117185222-4febdb082b2c"
} > natija/muhit.txt

: > natija/bench.txt; : > natija/old.txt; : > natija/new.txt; : > natija/olik.txt
for i in $(seq 10); do
	"${pin[@]}" go test -run '^$' -bench . -benchmem -count 1 . >> natija/bench.txt
	(cd _video/literal && "${pin[@]}" go test -run '^$' -bench '^BenchmarkMap$' -benchmem -count 1 .) >> natija/old.txt
	"${pin[@]}" go test -run '^$' -bench '^BenchmarkMap$' -benchmem -count 1 . >> natija/new.txt
	(cd _video/olik && "${pin[@]}" go test -run '^$' -bench . -count 1 .) >> natija/olik.txt
	echo "aylanish $i: $(cat /proc/loadavg)" >> natija/muhit.txt
done
echo "loadavg keyin: $(cat /proc/loadavg)" >> natija/muhit.txt
echo "yt-queue keyin: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)" >> natija/muhit.txt
benchstat natija/old.txt natija/new.txt > natija/benchstat.txt
benchstat natija/bench.txt > natija/bench-stat.txt
