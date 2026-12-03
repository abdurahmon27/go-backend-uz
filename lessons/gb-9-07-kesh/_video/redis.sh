#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
docker compose exec -T redis redis-cli SET catalog:v1:1 1200000 EX 5
docker compose exec -T redis redis-cli GET catalog:v1:1
docker compose exec -T redis redis-cli DEL catalog:v1:1
