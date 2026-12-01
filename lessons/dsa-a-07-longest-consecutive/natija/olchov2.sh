#!/usr/bin/env bash
# Ikkinchi oʻlchov (README «Oʻlchovlar», «yuklama»): sort va set n = 100 000 da har aylanishda yonma-yon,
# aylanish davomida mashinaning qolgan 11 yadrosi qanchalik band boʻlgani bilan birga yoziladi (/proc/stat).
# Papka ildizidan: bash natija/olchov2.sh   →  natija/bench3.txt, natija/yuklama.txt
# OUT=-render bash natija/olchov2.sh       →  natija/bench3-render.txt, natija/yuklama-render.txt (render paytida)
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
CPU=${CPU:-4}
ROUNDS=${ROUNDS:-30}
OUT=${OUT:-}
bin=$(mktemp -d)
go test -c -o "$bin/bench.test" .
busy() { grep '^cpu[0-9]' /proc/stat | awk -v me="cpu$CPU" '$1!=me{t=0;for(i=2;i<=11;i++)t+=$i; T+=t; I+=$5+$6} END{print T, I}'; }
echo "olchov2: $(date -Is) taskset -c $CPU, $ROUNDS aylanish, yt-queue $(systemctl --user is-active yt-queue 2>/dev/null || echo yoʻq), loadavg $(cat /proc/loadavg)" >> natija/muhit.txt
: > natija/bench3$OUT.txt
: > natija/yuklama$OUT.txt
for r in $(seq 1 "$ROUNDS"); do
  read -r t1 i1 < <(busy)
  out=$(taskset -c "$CPU" "$bin/bench.test" -test.run '^$' -test.bench 'Longest' -test.count 1 -test.benchmem)
  read -r t2 i2 < <(busy)
  echo "$out" >> natija/bench3$OUT.txt
  b=$(awk -v t="$((t2 - t1))" -v i="$((i2 - i1))" 'BEGIN{printf "%.0f", 100 * (1 - i / t)}')
  s=$(echo "$out" | awk '/impl=sort/{print $3}'); m=$(echo "$out" | awk '/impl=set/{print $3}')
  echo "$r band=${b}% sort=$s set=$m set/sort=$(awk -v a="$m" -v b="$s" 'BEGIN{printf "%.2f", a / b}')" >> natija/yuklama$OUT.txt
done
echo "olchov2: tugadi $(date -Is), loadavg $(cat /proc/loadavg)" >> natija/muhit.txt
rm -rf "$bin"
