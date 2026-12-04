#!/usr/bin/env bash
# Qoʻshimcha oʻlchovlar (critic'lardan keyin): BenchmarkCycle (n = 10³ … 10⁵), BenchmarkMiddle, BenchmarkPalindrome
# (starter va solution). bash natija/extra.sh [CPU]. 10 raund, har birida har benchmark -count 1.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOMAXPROCS=1
CPU=${1:-4}
BENCHSTAT=${BENCHSTAT:-$(go env GOPATH)/bin/benchstat}
bin=$(mktemp -d "${TMPDIR:-/tmp}/dsa-b-08-extra-XXXXXX")
trap 'rm -rf "$bin"' EXIT
go test -c -o "$bin/starter.test" .
(cd solution && go test -c -o "$bin/solution.test" .)
{ date -Iseconds; echo "CPU=$CPU sibling=$(cat /sys/devices/system/cpu/cpu$CPU/topology/thread_siblings_list)"; bash natija/cpu-check.sh 1; } > natija/muhit-extra.txt
: > natija/bench-cycle-n.txt; : > natija/bench-middle.txt; : > natija/bench-palindrome-starter.txt; : > natija/bench-palindrome-solution.txt
for round in $(seq 1 10); do
 echo "round $round $(date +%T) load $(cat /proc/loadavg)" >> natija/muhit-extra.txt
 taskset -c "$CPU" "$bin/starter.test" -test.run '^$' -test.bench 'BenchmarkCycle/' -test.benchtime 200ms -test.count 1 -test.benchmem >> natija/bench-cycle-n.txt
 taskset -c "$CPU" "$bin/starter.test" -test.run '^$' -test.bench 'BenchmarkMiddle/' -test.benchtime 200ms -test.count 1 -test.benchmem >> natija/bench-middle.txt
 taskset -c "$CPU" "$bin/starter.test" -test.run '^$' -test.bench 'BenchmarkPalindrome/' -test.benchtime 200ms -test.count 1 -test.benchmem >> natija/bench-palindrome-starter.txt
 taskset -c "$CPU" "$bin/solution.test" -test.run '^$' -test.bench 'BenchmarkPalindrome/' -test.benchtime 200ms -test.count 1 -test.benchmem >> natija/bench-palindrome-solution.txt
done
echo "load after $(cat /proc/loadavg) queue=$(systemctl --user is-active yt-queue || true)" >> natija/muhit-extra.txt
"$BENCHSTAT" -col /impl natija/bench-cycle-n.txt > natija/benchstat-cycle-n.txt
"$BENCHSTAT" -col /impl natija/bench-middle.txt > natija/benchstat-middle.txt
"$BENCHSTAT" starter=natija/bench-palindrome-starter.txt solution=natija/bench-palindrome-solution.txt > natija/benchstat-palindrome.txt
