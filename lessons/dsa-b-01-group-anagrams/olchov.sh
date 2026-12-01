#!/usr/bin/env bash
# DSA-B.01 oʻlchovlari (README "Oʻlchovlar"). Papka ildizidan: bash olchov.sh [yadro]
# 10 aylanish, har birida hamma oʻlchov bir martadan, navbat bilan (interleaved):
# render navbati kabi fon yuklamasi hamma variantga teng tushadi. Bitta P-yadroga bogʻlanadi.
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
CPU=${1:-3}
ROUNDS=${ROUNDS:-10}
bin=$(mktemp -d)
go build -o "$bin/doubling" .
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

: > natija/doubling.txt
: > natija/bench.txt
: > natija/chegara.txt
for r in $(seq 1 "$ROUNDS"); do
	echo "aylanish $r: loadavg $(cat /proc/loadavg)" >> natija/muhit.txt
	for run in "brute 64" "string 1024" "arr26 1024"; do
		# shellcheck disable=SC2086
		taskset -c "$CPU" "$bin/doubling" $run | awk -v r="$r" -v v="${run%% *}" 'NR>1{print r, v, $1, $2}' >> natija/doubling.txt
	done
	taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench 'IsAnagram|Group' -test.count 1 -test.benchmem >> natija/bench.txt
	taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench 'Chegara' -test.count 1 -test.benchmem -chegara >> natija/chegara.txt
done
echo "loadavg keyin: $(cat /proc/loadavg)" >> natija/muhit.txt
echo "yt-queue keyin: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)" >> natija/muhit.txt
# videodagi buyruqlar uchun: har masala oʻz faylida (sarlavha qatorlari + oʻsha benchmark qatorlari)
grep -v '^BenchmarkGroup' natija/bench.txt > natija/anagram.txt
grep -v -e '^BenchmarkIsAnagram' -e 'impl=arr26u8' natija/bench.txt > natija/group.txt
grep -v -e '^BenchmarkIsAnagram' -e 'impl=string' natija/bench.txt > natija/kalit.txt
benchstat -col /impl natija/anagram.txt > natija/benchstat-242.txt
benchstat -col /impl natija/group.txt > natija/benchstat-49.txt
benchstat -col /impl natija/kalit.txt > natija/benchstat-kalit.txt
benchstat -col /impl natija/chegara.txt > natija/benchstat-chegara.txt
rm -rf "$bin"
