#!/bin/sh
set -eu
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
mkdir -p _video/evidence
# Both variants execute in the same process, on one CPU, GOMAXPROCS=1.
GOMAXPROCS=1 taskset -c 2 go test ./internal/metrics -run '^$' -bench '^BenchmarkRequest$' -benchmem -count=10 -benchtime=300ms > _video/evidence/bench.txt
"${BENCHSTAT:-benchstat}" _video/evidence/bench.txt > _video/evidence/benchstat.txt
cat _video/evidence/benchstat.txt
