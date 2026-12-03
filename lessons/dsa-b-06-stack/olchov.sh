#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOMAXPROCS=1
CPU=${1:-0}
ROUNDS=${ROUNDS:-10}
BENCHSTAT=${BENCHSTAT:-$(go env GOPATH)/bin/benchstat}
bin=$(mktemp -d /tmp/dsa-b-06-measure-XXXXXX)
trap 'rm -rf "$bin"' EXIT
go build -o "$bin/dsa" .
go build -o "$bin/heap" ./_video/heap
go test -c -o "$bin/bench.test" .
{
 date -Iseconds
 go version
 lscpu | rg 'Model name'
 echo "CPU=$CPU sibling=$(cat /sys/devices/system/cpu/cpu$CPU/topology/thread_siblings_list) GOMAXPROCS=1 CGO_ENABLED=0"
 go version -m "$BENCHSTAT"
 echo "queue=$(systemctl --user is-active yt-queue || true)"
 echo "load before: $(cat /proc/loadavg)"
 ps -eo pid,psr,pcpu,args --sort=-pcpu | head -12
} > natija/muhit.txt
for mode in demo receiver counts costs;do taskset -c "$CPU" "$bin/dsa" "$mode" > "natija/$mode.txt";done
: > natija/bench.txt
: > natija/heap.txt
: > natija/doubling.txt
for round in $(seq 1 "$ROUNDS");do
 echo "round $round load $(cat /proc/loadavg)" >> natija/muhit.txt
 if ((round%2));then impls=(brute stack);modes=(leak clear);else impls=(stack brute);modes=(clear leak);fi
 for impl in "${impls[@]}";do
  taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "BenchmarkDaily/n=.*/impl=$impl" -test.benchtime 100ms -test.count 1 -test.benchmem >> natija/bench.txt
  taskset -c "$CPU" "$bin/dsa" doubling "$impl" | awk -v r="$round" -v impl="$impl" 'NR>1{print r,impl,$1,$2,$3}' >> natija/doubling.txt
 done
 for mode in "${modes[@]}";do taskset -c "$CPU" "$bin/heap" "$mode" >> natija/heap.txt;done
done
{
 echo "load after: $(cat /proc/loadavg)"
 echo "queue after: $(systemctl --user is-active yt-queue || true)"
} >> natija/muhit.txt
"$BENCHSTAT" -col /impl natija/bench.txt > natija/benchstat.txt
