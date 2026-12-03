#!/usr/bin/env bash
# Takroriy oʻlchov: benchtime 500ms, 10 aylanish, variant tartibi almashadi. bash natija/repeat.sh [CPU]
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOMAXPROCS=1
CPU=${1:-2}
BENCHSTAT=${BENCHSTAT:-$(go env GOPATH)/bin/benchstat}
bin=$(mktemp -d /tmp/dsa-b-07-repeat-XXXXXX)
trap 'rm -rf "$bin"' EXIT
go test -c -o "$bin/bench.test" .
echo "repeat start $(date -Iseconds) CPU=$CPU load $(cat /proc/loadavg) queue=$(systemctl --user is-active yt-queue || true)" >> natija/muhit.txt
: > natija/bench-queue-repeat.txt
: > natija/bench-window-repeat.txt
for round in $(seq 1 10); do
 if ((round % 2)); then qi='ring-mod ring-at slice chan'; wi='brute deque'; else qi='chan slice ring-at ring-mod'; wi='deque brute'; fi
 for q in $qi; do taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "BenchmarkQueue/impl=$q\$" -test.benchtime 500ms -test.count 1 -test.benchmem >> natija/bench-queue-repeat.txt; done
 for w in $wi; do taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "BenchmarkWindow/k=1024/impl=$w\$" -test.benchtime 500ms -test.count 1 -test.benchmem >> natija/bench-window-repeat.txt; done
done
echo "repeat end $(date -Iseconds) load $(cat /proc/loadavg) queue=$(systemctl --user is-active yt-queue || true)" >> natija/muhit.txt
"$BENCHSTAT" -col /impl natija/bench-queue-repeat.txt > natija/benchstat-queue-repeat.txt
"$BENCHSTAT" -col /impl natija/bench-window-repeat.txt > natija/benchstat-window-repeat.txt
