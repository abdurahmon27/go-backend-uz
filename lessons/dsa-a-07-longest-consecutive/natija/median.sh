#!/usr/bin/env bash
# natija/doubling$OUT.txt (aylanish versiya n ms; OUT=-tinch yoki -render) → har versiya va n uchun mediana ms, chorak oraligʻi (IQR) va
# medianalar nisbati T(n)/T(n/2).  bash natija/median.sh [versiya] [nisbat]
#   bash natija/median.sh           → jadval: versiya n mediana_ms q1 q3 nisbat
#   bash natija/median.sh map nisbat → grafik uchun "n nisbat" qatorlari
set -euo pipefail
cd "$(dirname "$0")"
sort -k2,2 -k3,3n -k4,4g "doubling${OUT:-}.txt" | awk -v want="${1:-}" -v mode="${2:-}" '
  { k = $2 " " $3; c[k]++; v[k, c[k]] = $4; if (!(k in seen)) { seen[k] = 1; order[++m] = k } }
  END {
    for (i = 1; i <= m; i++) {
      k = order[i]; n = c[k]; split(k, a, " ")
      med = (n % 2) ? v[k, (n + 1) / 2] : (v[k, n / 2] + v[k, n / 2 + 1]) / 2
      q1 = v[k, int((n + 3) / 4)]; q3 = v[k, int((3 * n + 3) / 4)]
      r = (a[1] == pv && a[2] == 2 * pn) ? sprintf("%.2f", med / pm) : "-"
      if (want == "") printf "%-5s %8d %10.3f %10.3f %10.3f %6s\n", a[1], a[2], med, q1, q3, r
      else if (a[1] == want && mode == "nisbat" && r != "-") print a[2], r
      else if (a[1] == want && mode != "nisbat") print a[2], med
      pv = a[1]; pn = a[2]; pm = med
    }
  }'
