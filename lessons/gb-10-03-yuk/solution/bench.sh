#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p _video/evidence
export CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4 GOMAXPROCS=1
export OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:14383
TRACE_BENCH=noop taskset -c 2 go test ./internal/tracing -run '^$' -bench '^BenchmarkHTTP$' -count=10 -benchtime=300ms > _video/evidence/noop.txt
TRACE_BENCH=otlp taskset -c 2 go test ./internal/tracing -run '^$' -bench '^BenchmarkHTTP$' -count=10 -benchtime=300ms > _video/evidence/otlp.txt
"${BENCHSTAT:-$(go env GOPATH)/bin/benchstat}" _video/evidence/noop.txt _video/evidence/otlp.txt > _video/evidence/benchstat.txt
python3 - <<'PY'
from pathlib import Path
import re
s=Path('_video/evidence/benchstat.txt').read_text()
x=re.search(r'^HTTP\s+([\d.]+)([numµ]) ± (\S+)\s+([\d.]+)([numµ]) ± (\S+)',s,re.M)
assert x,s
units={'n':1.,'u':1000.,'µ':1000.,'m':1000000.} # sec/op jadvali; hammasini ns/opga aylantiramiz
out=f'noop {float(x[1])*units[x[2]]:.1f} ns/op\nOTLP {float(x[4])*units[x[5]]:.1f} ns/op\nn=10, sinxron OTLP/HTTP'
print(out)
Path('_video/evidence/bench.txt').write_text(out+'\n')
PY
