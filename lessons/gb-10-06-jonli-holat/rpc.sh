#!/bin/sh
set -eu
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
case "${1:-call}" in
 call|deadline|codes|wire) exec go run ./cmd/rpclab "${1:-call}" ;;
 generate)
  tools/bin/buf generate
  test -s internal/stockpb/stock.pb.go
  test -s internal/stockpb/stock_grpc.pb.go
  printf '%s\n' 'stock.pb.go' 'stock_grpc.pb.go' ;;
 rename)
  tools/bin/buf breaking _rpc/rename --against _rpc/base
  printf '%s\n' 'WIRE: OK'
  # FILE also protects generated source and names. A rename must fail here.
  if (cd _rpc/rename && ../../tools/bin/buf breaking --against ../base --config ../file.yaml) > _rpc/evidence/rename-file.txt 2>&1; then
   printf '%s\n' 'XATO: FILE rename xatosini topmadi' >&2
   exit 1
  fi
  grep 'changed name' _rpc/evidence/rename-file.txt ;;
 renumber)
  if tools/bin/buf breaking _rpc/renumber --against _rpc/base > _rpc/evidence/renumber.txt 2>&1; then
   printf '%s\n' 'XATO: WIRE renumber xatosini topmadi' >&2
   exit 1
  fi
  grep 'Previously present field "2"' _rpc/evidence/renumber.txt ;;
 bench) exec python3 _rpc/bench.py ;;
 latency|allocs) exec python3 _rpc/summary.py "$1" ;;
 test) exec go test ./... ;;
 *) printf '%s\n' 'call | deadline | codes | wire | generate | rename | renumber | bench | latency | allocs | test' >&2; exit 2 ;;
esac
