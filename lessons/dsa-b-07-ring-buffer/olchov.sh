#!/usr/bin/env bash
# Hamma oʻlchov: bash olchov.sh [CPU]. Natijalar natija/ ga yoziladi.
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOMAXPROCS=1
CPU=${1:-2}
ROUNDS=${ROUNDS:-10}
BENCHSTAT=${BENCHSTAT:-$(go env GOPATH)/bin/benchstat}
bin=$(mktemp -d /tmp/dsa-b-07-measure-XXXXXX)
trap 'rm -rf "$bin"' EXIT
go build -o "$bin/dsa" .
go build -o "$bin/qoldiq" ./_video/qoldiq
go test -c -o "$bin/bench.test" .
{
 date -Iseconds
 go version
 lscpu | grep 'Model name'
 echo "CPU=$CPU sibling=$(cat /sys/devices/system/cpu/cpu$CPU/topology/thread_siblings_list) GOMAXPROCS=1 CGO_ENABLED=0"
 go version -m "$BENCHSTAT" | head -3
 echo "queue=$(systemctl --user is-active yt-queue || true)"
 echo "load before: $(cat /proc/loadavg)"
 ps -eo pid,psr,pcpu,comm --sort=-pcpu | head -8
} > natija/muhit.txt
taskset -c "$CPU" "$bin/dsa" demo > natija/demo.txt
taskset -c "$CPU" "$bin/dsa" counts > natija/counts.txt
taskset -c "$CPU" "$bin/dsa" xato > natija/xato.txt 2>&1 || true
: > natija/bench-queue.txt
: > natija/bench-window.txt
: > natija/qoldiq.txt
: > natija/doubling.txt
for round in $(seq 1 "$ROUNDS"); do
 echo "round $round load $(cat /proc/loadavg)" >> natija/muhit.txt
 if ((round % 2)); then impls=(brute deque); modes=(slice slice-nol ring chan); qi='ring-mod|ring-at|slice|chan'
 else impls=(deque brute); modes=(chan ring slice-nol slice); qi='chan|slice|ring-at|ring-mod'; fi
 for q in ${qi//|/ }; do
  taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "BenchmarkQueue/impl=$q\$" -test.benchtime 200ms -test.count 1 -test.benchmem >> natija/bench-queue.txt
 done
 for impl in "${impls[@]}"; do
  taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench "BenchmarkWindow/k=1024/impl=$impl\$" -test.benchtime 200ms -test.count 1 -test.benchmem >> natija/bench-window.txt
  taskset -c "$CPU" "$bin/dsa" doubling "$impl" | awk -v r="$round" -v impl="$impl" 'NR>1{print r,impl,$1,$2,$3}' >> natija/doubling.txt
 done
 for mode in "${modes[@]}"; do taskset -c "$CPU" "$bin/qoldiq" "$mode" >> natija/qoldiq.txt; done
done
{
 echo "load after: $(cat /proc/loadavg)"
 echo "queue after: $(systemctl --user is-active yt-queue || true)"
} >> natija/muhit.txt
"$BENCHSTAT" -col /impl natija/bench-queue.txt > natija/benchstat-queue.txt
"$BENCHSTAT" -col /impl natija/bench-window.txt > natija/benchstat-window.txt
# doubling medianasi (har n va impl uchun 10 namuna)
awk '{print $2, $3, $4}' natija/doubling.txt | sort -k1,1 -k2,2n -k3,3g | awk '
 {k=$1" "$2; v[k]=v[k]" "$3; c[k]++}
 END{for (k in v){n=split(substr(v[k],2),a," "); asort(a); m=(n%2)?a[(n+1)/2]:(a[n/2]+a[n/2+1])/2; print k, m}}' \
 | sort -k1,1 -k2,2n | awk 'BEGIN{print "impl n median_ms ratio"} {r=(p[$1]>0)?sprintf("%.2f",$3/p[$1]):"-"; printf "%s %s %.6f %s\n",$1,$2,$3,r; p[$1]=$3}' > natija/doubling-summary.txt
