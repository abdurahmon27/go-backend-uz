#!/bin/sh
set -eu
export CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4
cd "$(dirname "$0")"
exec python3 _video/lab.py "$@"
