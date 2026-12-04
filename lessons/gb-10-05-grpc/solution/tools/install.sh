#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
export GOBIN="$PWD/tools/bin"
mkdir -p "$GOBIN"
go install github.com/bufbuild/buf/cmd/buf@v1.50.0
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
go install golang.org/x/perf/cmd/benchstat@v0.0.0-20261117185222-4febdb082b2c
