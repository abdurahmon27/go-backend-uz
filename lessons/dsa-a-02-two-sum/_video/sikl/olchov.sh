#!/usr/bin/env bash
# Quiz oʻlchovi: worstCase sikldan oldin va sikl ichida. 10 aylanish, navbat bilan (-count 1).
# Natija: ../../natija/sikl.txt (old = Tashqarida, new = Ichida; benchstat natija/sikl.txt)
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
: > ../../natija/sikl.txt
for i in $(seq 10); do taskset -c "${1:-1}" go test -run '^$' -bench . -benchmem -count 1 . >> ../../natija/sikl.txt; done
