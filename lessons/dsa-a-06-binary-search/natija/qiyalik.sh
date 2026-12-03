#!/usr/bin/env bash
# binary search: n ikki barobar oshganda bitta chaqiruvga qoʻshiladigan vaqt (ns), eng kichik kvadratlar
# bilan: T(n) ≈ a + b·log₂ n, n = 2¹⁰ … 2^MAX (standart 2¹⁶). Medianalar median.sh'dan.
#   bash natija/qiyalik.sh [fayl] [MAX]
set -euo pipefail
cd "$(dirname "$0")"
DOUBLING=${1:-doubling.txt} bash median.sh binary | awk -v max="${2:-16}" '
  { k = log($1) / log(2); if (k <= max) { n++; sx += k; sy += $2; sxx += k*k; sxy += k*$2 } }
  END { b = (n*sxy - sx*sy) / (n*sxx - sx*sx); printf "n = 2^10 … 2^%d: +%.1f ns har ikki barobarda (%d nuqta)\n", max, b, n }'
