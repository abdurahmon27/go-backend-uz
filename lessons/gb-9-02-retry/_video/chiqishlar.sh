#!/usr/bin/env bash
# GB-9.02 videosidagi hamma chiqishlar: shu papkaning ildizida ishga tushiring (Postgres kerak emas).
#   bash _video/chiqishlar.sh > _video/chiqishlar.txt
# Har bosim yugurishi «ms son» qatorlarini ham _video/gist-*.txt'ga yozadi (videodagi grafik shulardan).
set -euo pipefail
export GOTOOLCHAIN=${GOTOOLCHAIN:-go1.27.4} CGO_ENABLED=0
go version
go build -o "${TMPDIR:-/tmp}/gb902-bosim" ./cmd/bosim
bosim="${TMPDIR:-/tmp}/gb902-bosim"

echo '$ go run ./cmd/xatolar'
go run ./cmd/xatolar

run() { # run <nom> <flaglar…>
  local name=$1; shift
  echo "\$ go run ./cmd/bosim $*"
  "$bosim" "$@" -gist > "_video/gist-$name.txt"
  head -2 "_video/gist-$name.txt"
}
run tekis -jitter=false -budget=false
run jitter -budget=false
run yiqilgan -yiqilgan -budget=false
run yiqilgan-budget -yiqilgan
run budget                       # qoʻshimcha: provayder band (yiqilmagan) + budget — videoda faqat aytiladi
rm -f "$bosim"
