#!/usr/bin/env bash
# 10 aylanish; har birida barcha o'lcham va usullar bir martadan. Queue to'xtatilmaydi.
set -euo pipefail
cd "$(dirname "$0")"
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
bench_core=${1:-4}
bench_tmp=$(mktemp -d /tmp/dsa-b-04-bench-XXXXXX)
trap 'rm -rf "$bench_tmp"' EXIT
go test -c -o "$bench_tmp/bench.test" .
{
 date -Iseconds
 go version
 lscpu | rg 'Model name'
 echo "core=$bench_core sibling=$(cat /sys/devices/system/cpu/cpu$bench_core/topology/thread_siblings_list)"
 go version -m /home/haywan/go/bin/benchstat
 systemctl --user is-active yt-queue
 cat /proc/loadavg
 ps -eo pid,psr,pcpu,comm --sort=-pcpu | head -12
} > natija/muhit.txt
: > natija/bench.txt
for round in $(seq 1 10); do
 echo "round=$round $(date -Iseconds) load=$(cat /proc/loadavg)" >> natija/muhit.txt
 taskset -c "$bench_core" "$bench_tmp/bench.test" -test.run '^$' -test.bench 'Window|Longest' -test.benchmem -test.benchtime 50ms -test.count 1 >> natija/bench.txt
 echo "round=$round tugadi"
done
{
 date -Iseconds
 cat /proc/loadavg
 systemctl --user is-active yt-queue
} >> natija/muhit.txt
/home/haywan/go/bin/benchstat -filter '.name:Window' -row /n -col /impl natija/bench.txt > natija/benchstat.txt
/home/haywan/go/bin/benchstat -filter '.name:Longest' -row /n natija/bench.txt > natija/benchstat-longest.txt
