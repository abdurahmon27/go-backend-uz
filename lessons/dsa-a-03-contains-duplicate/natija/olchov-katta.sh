#!/usr/bin/env bash
# n = 2²³ da sort va map (README "Big O tezlik emas"). Papka ildizidan: bash natija/olchov-katta.sh
# 10 aylanish, har birida -count 1 (navbatma-navbat), taskset -c $CPU.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
CPU=${CPU:-6}
bin=$(mktemp -d)
go test -c -o "$bin/bench.test" .
echo "katta: loadavg oldin $(cat /proc/loadavg), yt-queue $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq)" >> natija/muhit.txt
: > natija/bench-katta.txt
for r in $(seq 1 10); do
  taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench Katta -test.count 1 -test.benchmem >> natija/bench-katta.txt
done
echo "katta: loadavg keyin $(cat /proc/loadavg)" >> natija/muhit.txt
benchstat -col /impl natija/bench-katta.txt > natija/benchstat-katta.txt
rm -rf "$bin"
