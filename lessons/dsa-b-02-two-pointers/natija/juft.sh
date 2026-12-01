#!/usr/bin/env bash
# natija/${3:-twosum.txt} → har aylanishdagi juft nisbatlar (A ns/op ÷ B ns/op), saralangan; research.md «Oʻlchovlar».
#   bash natija/juft.sh TwoSum/impl=map TwoSum/impl=pointers
set -euo pipefail
cd "$(dirname "$0")"
awk -v a="Benchmark$1" -v b="Benchmark$2" '
  $1 == a { x[++na] = $3 }
  $1 == b { y[++nb] = $3 }
  END { for (i = 1; i <= na && i <= nb; i++) printf "%.2f\n", x[i] / y[i] }' ${3:-twosum.txt} | sort -n | tr "\n" " "
echo
