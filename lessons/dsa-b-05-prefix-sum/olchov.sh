#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOMAXPROCS=1
core=${1:-2}
mkdir -p natija
scratch=$(mktemp -d /tmp/dsa-b-05-measure-XXXXXX)
trap 'rm -rf "$scratch"' EXIT
{
 date -u
 go version
 lscpu
 cat /proc/loadavg
 systemctl --user is-active yt-queue || true
 ps -eo pid,psr,pcpu,args --sort=-pcpu | head -20 || true
} > natija/muhit.txt
go test -c -o "$scratch/bench.test" .
go build -o "$scratch/doubling" ./cmd/doubling
: > natija/bench.txt
: > natija/doubling-brute.txt
: > natija/doubling-prefix.txt
for round in $(seq 1 10); do
 {
  printf 'round %s ' "$round"
  cat /proc/loadavg
  systemctl --user is-active yt-queue || true
 } >> natija/muhit.txt
 taskset -c "$core" "$scratch/bench.test" -test.run '^$' -test.bench Range -test.benchmem -test.benchtime 300ms -test.count 1 >> natija/bench.txt
 taskset -c "$core" "$scratch/doubling" -test.benchtime=60ms >> natija/doubling-brute.txt
 taskset -c "$core" "$scratch/doubling" -prefix -test.benchtime=60ms >> natija/doubling-prefix.txt
 printf 'round %s complete\n' "$round"
done
{
 date -u
 cat /proc/loadavg
 systemctl --user is-active yt-queue || true
} >> natija/muhit.txt
/home/haywan/go/bin/benchstat -col /impl natija/bench.txt > natija/benchstat.txt
go version -m /home/haywan/go/bin/benchstat > natija/benchstat-version.txt
