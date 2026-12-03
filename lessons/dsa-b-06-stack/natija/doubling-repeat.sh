#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOMAXPROCS=1
bin=$(mktemp /tmp/dsa-b-06-doubling-XXXXXX)
trap 'rm -f "$bin"' EXIT
go build -o "$bin" .
: > natija/doubling-precise.txt
for round in $(seq 1 10);do
 for impl in brute stack;do
  taskset -c 0 "$bin" doubling "$impl" | awk -v r="$round" -v impl="$impl" 'NR>1{print r,impl,$1,$2,$3}' >> natija/doubling-precise.txt
 done
done
