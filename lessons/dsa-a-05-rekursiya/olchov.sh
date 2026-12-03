#!/usr/bin/env bash
# DSA-A.05 oʻlchovlari (README «Oʻlchovlar»). Papka ildizidan: bash olchov.sh [yadro]
# Sanoqlar (chaqiruvlar, koʻpaytirishlar, stack baytlari) deterministik: bir marta. Vaqt oʻlchovlari
# 10 aylanishda, navbat bilan (interleaved): fon yuklamasi hamma variantga teng tushadi. Hammasi bitta P-yadroda.
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
export PATH="$PATH:$(go env GOPATH)/bin"
CPU=${1:-4}
ROUNDS=${ROUNDS:-10}
bin=$(mktemp -d)
go build -o "$bin/dsa" .
go build -o "$bin/toshish" ./_video/toshish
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

# deterministik sanoqlar va xatolar
taskset -c "$CPU" "$bin/dsa" pow > natija/pow.txt
for r in 1 2 3; do taskset -c "$CPU" "$bin/dsa" sikl; done > natija/sikl.txt
for r in 1 2 3; do taskset -c "$CPU" "$bin/dsa" stack; done > natija/stack3.txt
head -6 natija/stack3.txt > natija/stack.txt
for arg in "" kichik; do
	echo "\$ go run ./_video/toshish $arg"
	set +e
	out=$(taskset -c "$CPU" "$bin/toshish" $arg 2>&1)
	code=$?
	set -e
	echo "$out" | head -3
	echo "… ($(echo "$out" | wc -l) qator; 'recover:' qatorlari: $(echo "$out" | grep -c '^recover:' || true))"
	echo "exit status $code"
done > natija/toshish.txt
(go run ./_video/xato 2>&1 || true) > natija/xato.txt
go run ./_video/json > natija/json.txt
go run ./_video/ikki > natija/ikki.txt
taskset -c "$CPU" go run ./_video/boshlangich > natija/boshlangich.txt
{
	go build -gcflags=-S -o /dev/null . 2>&1 | grep -E 'TEXT.*main\.(powRec|fib|myPow)\(' | sed 's/.*TEXT/TEXT/'
	go tool objdump -s 'main.powRec$' "$bin/dsa" | grep -E 'CMPQ SP|SUBQ|ADDQ \$-|CALL main'
} > natija/kadr.txt

: > natija/bench.txt
: > natija/sanoq-all.txt
for r in $(seq 1 "$ROUNDS"); do
	echo "aylanish $r: loadavg $(cat /proc/loadavg) yt-queue $(systemctl --user is-active yt-queue 2>/dev/null || true)" >> natija/muhit.txt
	if [ $((r % 2)) -eq 1 ]; then F="oddiy memo"; P="sikl tez"; else F="memo oddiy"; P="tez sikl"; fi
	for impl in $F; do
		taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "^BenchmarkFib$/impl=$impl" -test.count 1 -test.benchmem >> natija/bench.txt
	done
	for impl in $P; do
		taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "^BenchmarkPow$/impl=$impl" -test.count 1 -test.benchmem >> natija/bench.txt
	done
	taskset -c "$CPU" "$bin/dsa" sanoq | awk -v r="$r" 'NR>1{print r, $0}' >> natija/sanoq-all.txt
done
echo "loadavg keyin: $(cat /proc/loadavg)" >> natija/muhit.txt
echo "yt-queue keyin: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)" >> natija/muhit.txt
grep -v '^BenchmarkPow' natija/bench.txt > natija/fib.txt
grep -v '^BenchmarkFib' natija/bench.txt > natija/powbench.txt
benchstat -col /impl natija/fib.txt > natija/benchstat-fib.txt
benchstat -col /impl natija/powbench.txt > natija/benchstat-pow.txt
bash natija/median.sh > natija/sanoq.txt
rm -rf "$bin"
