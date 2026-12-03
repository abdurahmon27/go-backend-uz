#!/usr/bin/env bash
# Ring Push+Pop: backlog 16 / 1024 / 65536, 10 aylanish, tartib almashadi. bash natija/backlog.sh [CPU]
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOMAXPROCS=1
CPU=${1:-2}
BENCHSTAT=${BENCHSTAT:-$(go env GOPATH)/bin/benchstat}
bin=$(mktemp -d /tmp/dsa-b-07-backlog-XXXXXX); trap 'rm -rf "$bin"' EXIT
go test -c -o "$bin/bench.test" .
echo "backlog start $(date -Iseconds) CPU=$CPU load $(cat /proc/loadavg) queue=$(systemctl --user is-active yt-queue || true)" >> natija/muhit.txt
: > natija/bench-backlog.txt
for round in $(seq 1 10); do
 if ((round % 2)); then bl='16 1024 65536'; else bl='65536 1024 16'; fi
 for b in $bl; do taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "BenchmarkRingBacklog/backlog=$b\$" -test.benchtime 100ms -test.count 1 >> natija/bench-backlog.txt; done
done
echo "backlog end $(date -Iseconds) load $(cat /proc/loadavg)" >> natija/muhit.txt
"$BENCHSTAT" -col /backlog natija/bench-backlog.txt > natija/benchstat-backlog.txt
