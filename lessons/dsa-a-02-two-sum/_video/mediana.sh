#!/usr/bin/env bash
# natija/bench.txt'dan BenchmarkTwoSum/<usul>/n=N medianasini chiqaradi: "N ns" qatorlari (grafik uchun).
# Ishlatish: _video/mediana.sh brute|map
set -euo pipefail
cd "$(dirname "$0")/.."
grep "^BenchmarkTwoSum/$1/" natija/bench.txt | awk '{split($1, a, "n="); print a[2], $3}' | sort -k1,1n -k2,2g |
	awk '{n[$1]++; v[$1, n[$1]] = $2} END {for (k in n) {c = n[k]; m = (c % 2) ? v[k, (c + 1) / 2] : (v[k, c / 2] + v[k, c / 2 + 1]) / 2; print k, m}}' | sort -n
