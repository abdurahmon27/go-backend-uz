#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOMAXPROCS=1
BENCHSTAT=${BENCHSTAT:-$(go env GOPATH)/bin/benchstat}
bin=$(mktemp /tmp/dsa-b-06-repeat-XXXXXX)
trap 'rm -f "$bin"' EXIT
go test -c -o "$bin" .
: > natija/bench-repeat.txt
echo "repeat before $(cat /proc/loadavg)" >> natija/muhit.txt
for round in $(seq 1 10);do
 if ((round%2));then impls=(brute stack);else impls=(stack brute);fi
 for impl in "${impls[@]}";do
  taskset -c 0 "$bin" -test.run '^$' -test.bench "BenchmarkDaily/n=.*/impl=$impl" -test.benchtime 300ms -test.count 1 -test.benchmem >> natija/bench-repeat.txt
 done
done
echo "repeat after $(cat /proc/loadavg) queue $(systemctl --user is-active yt-queue)" >> natija/muhit.txt
"$BENCHSTAT" -col /impl natija/bench-repeat.txt > natija/benchstat-repeat.txt
