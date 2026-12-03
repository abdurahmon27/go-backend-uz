#!/usr/bin/env bash
# DSA-A.04 oʻlchovlari (README «Oʻlchovlar»). Papka ildizidan: bash olchov.sh [yadro]
# Sanoqlar (sanoq, osish, append) deterministik: bir marta. Vaqt oʻlchovlari 10 aylanishda, navbat bilan
# (interleaved): fon yuklamasi hamma variantga teng tushadi. Hammasi bitta P-yadroga bogʻlanadi.
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
export PATH="$PATH:$(go env GOPATH)/bin"
CPU=${1:-6}
ROUNDS=${ROUNDS:-10}
bin=$(mktemp -d)
go build -o "$bin/dsa" .
go build -o "$bin/append" ./_video/append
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

# deterministik sanoqlar
taskset -c "$CPU" "$bin/dsa" sanoq royxat yoq > natija/sanoq.txt
taskset -c "$CPU" "$bin/dsa" sanoq plyus karra > natija/sanoq2.txt
taskset -c "$CPU" "$bin/dsa" osish > natija/osish.txt
taskset -c "$CPU" "$bin/dsa" hujum-sanoq > natija/hujum-sanoq.txt
taskset -c "$CPU" "$bin/append" > natija/append.txt
taskset -c "$CPU" "$bin/append" 1000000 > natija/append-1m.txt
for n in 1000 10000 100000 843777 1000000 1055745 10000000; do
	echo "$n $(taskset -c "$CPU" "$bin/append" "$n" | tail -1)"
done > natija/append-nisbat.txt
go run ./_video/xato > natija/xato.txt
taskset -c "$CPU" go run ./_video/kichraymaydi > natija/kichraymaydi.txt

: > natija/bench.txt
: > natija/maxput.txt
: > natija/doubling.txt
for r in $(seq 1 "$ROUNDS"); do
	echo "aylanish $r: loadavg $(cat /proc/loadavg) yt-queue $(systemctl --user is-active yt-queue 2>/dev/null || true)" >> natija/muhit.txt
	# variantlar tartibi har aylanishda almashadi (toq: ours/mod oldin, juft: gomap/seed oldin)
	if [ $((r % 2)) -eq 1 ]; then A=ours; B=gomap; C=mod; D=seed; else A=gomap; B=ours; C=seed; D=mod; fi
	for impl in $A $B; do
		taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "^BenchmarkPut$/impl=$impl" -test.benchtime 3x -test.count 1 -test.benchmem >> natija/bench.txt
		taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "^BenchmarkMaxPut$/impl=$impl" -test.benchtime 1x -test.count 1 >> natija/maxput.txt
	done
	for impl in $C $D; do
		taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "^BenchmarkHujum$/impl=$impl" -test.benchtime 3x -test.count 1 -test.benchmem >> natija/bench.txt
	done
	for v in hujum seed; do
		taskset -c "$CPU" "$bin/dsa" "$v" 1024 | awk -v r="$r" -v v="$v" 'NR>1{print r, v, $1, $2, $3}' >> natija/doubling.txt
	done
done
echo "loadavg keyin: $(cat /proc/loadavg)" >> natija/muhit.txt
echo "yt-queue keyin: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)" >> natija/muhit.txt
grep -v -e '^BenchmarkHujum' natija/bench.txt > natija/put.txt
grep -v -e '^BenchmarkPut' natija/bench.txt > natija/hujum.txt
benchstat -col /impl natija/put.txt > natija/benchstat-put.txt
benchstat -col /impl natija/hujum.txt > natija/benchstat-hujum.txt
benchstat -col /impl natija/maxput.txt > natija/benchstat-maxput.txt
rm -rf "$bin"
