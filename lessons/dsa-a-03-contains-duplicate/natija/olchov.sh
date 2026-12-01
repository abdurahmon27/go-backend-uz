#!/usr/bin/env bash
# Darsdagi hamma oʻlchov (README "Oʻlchovlar"). Papka ildizidan: bash natija/olchov.sh
# Versiyalar navbatma-navbat (interleaved) 10 aylanishda, bitta P-yadroga bogʻlangan (taskset -c $CPU):
# mashina band boʻlsa (render navbati), shovqin hamma versiyaga teng tushadi.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
CPU=${CPU:-6}
ROUNDS=${ROUNDS:-10}
bin=$(mktemp -d)
go build -o "$bin/doubling" .
go build -o "$bin/takror" ./_video/takror
go test -c -o "$bin/bench.test" .

{
  echo "sana: $(date -Is)"
  go version
  lscpu | grep 'Model name'
  echo "bogʻlash: taskset -c $CPU (P-yadro; sibling $(cat /sys/devices/system/cpu/cpu$CPU/topology/thread_siblings_list))"
  echo "benchstat: $(go version -m "$(command -v benchstat)" | awk '$1=="mod"{print $2, $3}')"
  echo "yt-queue: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)"
  echo "loadavg oldin: $(cat /proc/loadavg)"
} > natija/muhit.txt

: > natija/doubling.txt
: > natija/bench.txt
: > natija/takror.txt
for r in $(seq 1 "$ROUNDS"); do
  echo "aylanish $r: loadavg $(cat /proc/loadavg)" >> natija/muhit.txt
  for run in "brute 1024" "sort 1024" "map 1024" "sort 131072" "map 131072"; do
    taskset -c "$CPU" "$bin/doubling" $run | awk -v r="$r" -v v="${run%% *}" 'NR>1{print r, v, $1, $2}' >> natija/doubling.txt
  done
  taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench ContainsDuplicate -test.count 1 -test.benchmem >> natija/bench.txt
  if [ "$r" -le 3 ]; then
    for v in brute sort map; do
      taskset -c "$CPU" "$bin/takror" $v 1024 | awk -v r="$r" -v v="$v" 'NR>1{print r, v, $1, $2}' >> natija/takror.txt
    done
  fi
done
echo "loadavg keyin: $(cat /proc/loadavg)" >> natija/muhit.txt
echo "yt-queue keyin: $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)" >> natija/muhit.txt
benchstat -col /impl natija/bench.txt > natija/benchstat.txt
rm -rf "$bin"

# Qoʻshimcha (README "Oʻlchovlar"): xuddi shu n = 10⁵ sort va map E-yadroda (cpu10), 10 aylanish:
#   go test -c -o /tmp/b.test . && for i in $(seq 10); do taskset -c 10 /tmp/b.test -test.run '^$' \
#     -test.bench 'ContainsDuplicate/impl=(sort|map)' -test.count 1; done > natija/bench-ecore.txt
#   benchstat -col /impl natija/bench-ecore.txt > natija/benchstat-ecore.txt
