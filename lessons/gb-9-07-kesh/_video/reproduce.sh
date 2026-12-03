#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
for experiment in xato poyga versiya tolp olchov; do
  go run ./cmd/kesh -tajriba "$experiment"
done
