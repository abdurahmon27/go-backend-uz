#!/usr/bin/env bash
# DSA-A.06 oʻlchovlari (README "Oʻlchovlar"). Papka ildizidan: bash olchov.sh [yadro]
# 10 aylanish, har birida hamma oʻlchov bir martadan, navbat bilan (interleaved):
# render navbati kabi fon yuklamasi hamma variantga teng tushadi. Bitta P-yadroga bogʻlanadi.
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
export PATH="$PATH:$(go env GOPATH)/bin"
CPU=${1:-6}
ROUNDS=${ROUNDS:-10}
bin=$(mktemp -d)
go test -c -o "$bin/bench.test" .

{
	echo "sana: $(date -Iseconds)"
	go version
	lscpu | grep 'Model name'
	echo "bogʻlash: taskset -c $CPU (P-yadro; sibling $(cat /sys/devices/system/cpu/cpu$CPU/topology/thread_siblings_list))"
	echo "benchstat: $(go version -m "$(command -v benchstat)" | awk '$1=="mod"{print $2, $3}')"
	echo "yt-queue: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)"
	echo "loadavg oldin: $(cat /proc/loadavg)"
} > natija/muhit.txt

: > natija/million.txt
: > natija/doubling.txt
for r in $(seq 1 "$ROUNDS"); do
	echo "aylanish $r: loadavg $(cat /proc/loadavg); cpu$CPU sibling'ida: $(ps -eo psr=,pcpu=,comm= | awk -v c="$(cut -d- -f2 /sys/devices/system/cpu/cpu$CPU/topology/thread_siblings_list)" '$1==c && $2>5 {printf "%s %s%% ", $3, $2}')" >> natija/muhit.txt
	taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench 'Million' -test.count 1 >> natija/million.txt
	taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench 'Doubling' -test.count 1 >> natija/doubling.txt
done
echo "loadavg keyin: $(cat /proc/loadavg)" >> natija/muhit.txt
echo "yt-queue keyin: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)" >> natija/muhit.txt
benchstat -col /impl natija/million.txt > natija/benchstat-million.txt
benchstat -col /impl -row /n natija/doubling.txt > natija/benchstat-doubling.txt
rm -rf "$bin"
