#!/usr/bin/env bash
# natija/bench.txt → har aylanishdagi juft nisbatlar (A ns/op ÷ B ns/op), saralangan; research.md «Oʻlchovlar».
#   bash natija/juft.sh IsAnagram/impl=map IsAnagram/impl=arr
#   bash natija/juft.sh Group/impl=string Group/impl=arr26
#   bash natija/juft.sh Group/impl=arr26 Group/impl=arr26u8
set -euo pipefail
cd "$(dirname "$0")"
awk -v a="Benchmark$1" -v b="Benchmark$2" '
  $1 == a { x[++na] = $3 }
  $1 == b { y[++nb] = $3 }
  END { for (i = 1; i <= na && i <= nb; i++) printf "%.2f\n", x[i] / y[i] }' bench.txt | sort -n | tr "\n" " "
echo
