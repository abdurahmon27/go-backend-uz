#!/bin/sh
set -eu
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
exec python3 _gameday/run.py "$@"
