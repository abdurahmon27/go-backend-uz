#!/usr/bin/env bash
# Dead-code tuzogʻi oʻlchovi: 10 aylanish, navbat bilan (-count 1). Natija: ../../natija/olik.txt
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
: > ../../natija/olik.txt
for i in $(seq 10); do taskset -c "${1:-1}" go test -run '^$' -bench . -count 1 . >> ../../natija/olik.txt; done
