#!/bin/sh
set -eu
export CGO_ENABLED=0 GOTOOLCHAIN=go1.27.4
cd "$(dirname "$0")/.."
task_tmp=$(mktemp -d /tmp/gb-9-08-olchov-XXXXXX)
trap 'rm -rf "$task_tmp"' EXIT HUP INT TERM
go build -o "$task_tmp/server" ./cmd/bosimlab
go build -o "$task_tmp/yuk" ./cmd/yuk
"$task_tmp/yuk" -server "$task_tmp/server" -usul "${1:-chegara}" -json "_video/${1:-chegara}.json"
