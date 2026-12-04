#!/usr/bin/env bash
# Hamma oʻlchov: bash olchov.sh [CPU]. Natijalar natija/ ga yoziladi.
# Takror oʻlchov: TAG=-repeat BENCHTIME=500ms bash olchov.sh [CPU] → natija/*-repeat.txt
# Har raundda har variant alohida jarayonda, -test.count 1 (namunalar navbatma-navbat, ketma-ket emas).
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOMAXPROCS=1
CPU=${1:-4}
ROUNDS=${ROUNDS:-10}
TAG=${TAG:-}
BT=${BENCHTIME:-200ms}
BENCHSTAT=${BENCHSTAT:-$(go env GOPATH)/bin/benchstat}
bin=$(mktemp -d "${TMPDIR:-/tmp}/dsa-b-08-measure-XXXXXX")
trap 'rm -rf "$bin"' EXIT
go build -o "$bin/dsa" .
go test -c -o "$bin/bench.test" .
{
 date -Iseconds
 go version
 lscpu | grep 'Model name'
 echo "benchtime=$BT CPU=$CPU sibling=$(cat /sys/devices/system/cpu/cpu$CPU/topology/thread_siblings_list) GOMAXPROCS=1 CGO_ENABLED=0"
 for i in 0 2 3; do echo "cpu$CPU cache index$i: $(cat /sys/devices/system/cpu/cpu$CPU/cache/index$i/size)"; done
 go version -m "$BENCHSTAT" | head -3
 echo "queue=$(systemctl --user is-active yt-queue || true)"
 echo "load before: $(cat /proc/loadavg)"
} > natija/muhit$TAG.txt
for m in demo xato qadam stdlib; do taskset -c "$CPU" "$bin/dsa" "$m" > "natija/$m$TAG.txt"; done
: > natija/bench-walk$TAG.txt
: > natija/bench-cycle$TAG.txt
: > natija/doubling$TAG.txt
for round in $(seq 1 "$ROUNDS"); do
 echo "round $round start $(date +%T) load $(cat /proc/loadavg) queue=$(systemctl --user is-active yt-queue || true)" >> natija/muhit$TAG.txt
 if ((round % 2)); then impls=(slice tartibli aralash stdlib); cyc=(map floyd); dbl=(reverse floyd)
 else impls=(stdlib aralash tartibli slice); cyc=(floyd map); dbl=(floyd reverse); fi
 for impl in "${impls[@]}"; do
  taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "BenchmarkWalk/impl=$impl/" -test.benchtime "$BT" -test.count 1 >> natija/bench-walk$TAG.txt
 done
 for impl in "${cyc[@]}"; do
  taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "BenchmarkCycle/n=.*/impl=$impl\$" -test.benchtime "$BT" -test.count 1 -test.benchmem >> natija/bench-cycle$TAG.txt
 done
 for impl in "${dbl[@]}"; do
  taskset -c "$CPU" "$bin/dsa" doubling "$impl" | awk -v r="$round" -v impl="$impl" 'NR>1{print r,impl,$1,$2,$3}' >> natija/doubling$TAG.txt
 done
done
{
 echo "load after: $(cat /proc/loadavg)"
 echo "queue after: $(systemctl --user is-active yt-queue || true)"
 date -Iseconds
} >> natija/muhit$TAG.txt
# benchstat: ustunlar = variantlar (birinchisi slice — asos), qatorlar = n
"$BENCHSTAT" -col /impl natija/bench-walk$TAG.txt > natija/benchstat-walk$TAG.txt
"$BENCHSTAT" -col /impl natija/bench-cycle$TAG.txt > natija/benchstat-cycle$TAG.txt
# ns/el medianasi: har variant va n uchun 10 namuna
awk '/^BenchmarkWalk/{split($1,a,"/"); impl=substr(a[2],6); n=substr(a[3],3); sub(/-[0-9]+$/,"",n); print impl, n, $(NF-1)}' natija/bench-walk$TAG.txt \
 | sort -k1,1 -k2,2n -k3,3g | awk '
 {k=$1" "$2; v[k]=v[k]" "$3}
 END{for (k in v){n=split(substr(v[k],2),a," "); asort(a); m=(n%2)?a[(n+1)/2]:(a[n/2]+a[n/2+1])/2; printf "%s %.4f %.4f %.4f %d\n", k, m, a[1], a[n], n}}' \
 | sort -k1,1 -k2,2n | awk 'BEGIN{print "impl n median_ns_el min max samples"} {print}' > natija/walk-median$TAG.txt
# doubling medianasi
awk '{print $2, $3, $4}' natija/doubling$TAG.txt | sort -k1,1 -k2,2n -k3,3g | awk '
 {k=$1" "$2; v[k]=v[k]" "$3}
 END{for (k in v){n=split(substr(v[k],2),a," "); asort(a); m=(n%2)?a[(n+1)/2]:(a[n/2]+a[n/2+1])/2; print k, m}}' \
 | sort -k1,1 -k2,2n | awk 'BEGIN{print "impl n median_ms ratio"} {r=(p[$1]>0)?sprintf("%.2f",$3/p[$1]):"-"; printf "%s %s %.6f %s\n",$1,$2,$3,r; p[$1]=$3}' > natija/doubling-summary$TAG.txt
