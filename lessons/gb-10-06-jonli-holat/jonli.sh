#!/bin/sh
set -eu
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
cd "$(dirname "$0")"
exec python3 _stream/lab.py "$@"
