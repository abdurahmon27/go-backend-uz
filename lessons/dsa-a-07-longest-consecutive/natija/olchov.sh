#!/usr/bin/env bash
# Darsdagi doubling va BenchmarkAmal/Longest oʻlchovi (README «Oʻlchovlar»). Papka ildizidan: bash natija/olchov.sh
# Darsda: OUT=-render CPU=4 (13:52, render ishlayotgan) va OUT=-tinch CPU=6 (14:05, render yoʻq) → natija/*-render.txt, *-tinch.txt
# Versiyalar navbatma-navbat (interleaved) 10 aylanishda, bitta P-yadroga bogʻlangan (taskset -c $CPU):
# mashina band boʻlsa (render navbati), shovqin hamma versiyaga teng tushadi.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
CPU=${CPU:-4}
ROUNDS=${ROUNDS:-10}
OUT=${OUT:-}
bin=$(mktemp -d)
go build -o "$bin/doubling" .
go test -c -o "$bin/bench.test" .

{
  echo "sana: $(date -Is)"
  go version
  lscpu | grep 'Model name'
  echo "bogʻlash: taskset -c $CPU (P-yadro; sibling $(cat /sys/devices/system/cpu/cpu$CPU/topology/thread_siblings_list))"
  echo "benchstat: $(go version -m "$(command -v benchstat)" | awk '$1=="mod"{print $2, $3}')"
  echo "yt-queue: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)"
  echo "loadavg oldin: $(cat /proc/loadavg)"
} > natija/muhit$OUT.txt

: > natija/doubling$OUT.txt
: > natija/bench$OUT.txt
# band: aylanish davomida qolgan 11 yadro qanchalik band (/proc/stat), foiz
busy() { grep '^cpu[0-9]' /proc/stat | awk -v me="cpu$CPU" '$1!=me{t=0;for(i=2;i<=11;i++)t+=$i; T+=t; I+=$5+$6} END{print T, I}'; }
for r in $(seq 1 "$ROUNDS"); do
  read -r t1 i1 < <(busy)
  for run in "brute 32" "sort 16384" "set 16384"; do
    # shellcheck disable=SC2086
    taskset -c "$CPU" "$bin/doubling" $run | awk -v r="$r" -v v="${run%% *}" 'NR>1{print r, v, $1, $2}' >> natija/doubling$OUT.txt
  done
  taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench 'Amal|Longest' -test.count 1 -test.benchmem >> natija/bench$OUT.txt
  read -r t2 i2 < <(busy)
  echo "aylanish $r: loadavg $(cat /proc/loadavg), band $(awk -v t="$((t2 - t1))" -v i="$((i2 - i1))" 'BEGIN{printf "%.0f", 100 * (1 - i / t)}')%" >> natija/muhit$OUT.txt
done
echo "loadavg keyin: $(cat /proc/loadavg)" >> natija/muhit$OUT.txt
echo "yt-queue keyin: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)" >> natija/muhit$OUT.txt
# Amal va Longest alohida fayllarga (sarlavha qatorlari ikkalasida ham qoladi)
grep -v '^BenchmarkLongest' natija/bench$OUT.txt > natija/amal$OUT.txt
grep -v '^BenchmarkAmal' natija/bench$OUT.txt > natija/longest$OUT.txt
benchstat natija/amal$OUT.txt > natija/benchstat-amal$OUT.txt
benchstat -col /impl natija/longest$OUT.txt > natija/benchstat-longest$OUT.txt
rm -rf "$bin"
