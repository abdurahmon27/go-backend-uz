#!/usr/bin/env bash
# natija/koko.txt (go test -bench xom qatorlari) → har sub-benchmark uchun mediana ns/op.
#   bash natija/median.sh 'KokoM/impl=binary'     → grafik uchun "m ns" qatorlari
#   bash natija/median.sh 'KokoM/impl=binary' us  → oʻsha, mikrosekundda
#   bash natija/median.sh                      → jadval: nom x mediana_ns nisbat T(2x)/T(x) farq
set -euo pipefail
cd "$(dirname "$0")"
f=${KOKO:-koko.txt}
grep '^Benchmark' "$f" |
	sed -E 's|^Benchmark([A-Za-z]+(/impl=[a-z]+)?)(/[mn]=([0-9]+))?(-[0-9]+)?[[:space:]]+[0-9]+[[:space:]]+([0-9.]+) ns/op.*|\1 \4 \6|' |
	awk '{ if ($3 == "") { $3 = $2; $2 = 0 } print }' |
	sort -k1,1 -k2,2n -k3,3g | awk -v want="${1:-}" -v unit="${2:-ns}" '
  { k = $1 " " $2; c[k]++; v[k, c[k]] = $3; if (!(k in seen)) { seen[k] = 1; order[++m] = k } }
  END {
    for (i = 1; i <= m; i++) {
      k = order[i]; n = c[k]; split(k, a, " ")
      med = (n % 2) ? v[k, (n + 1) / 2] : (v[k, n / 2] + v[k, n / 2 + 1]) / 2
      r = (a[1] == pv && a[2] == 2 * pn) ? sprintf("%.2f %+.0f", med / pm, med - pm) : "- -"
      if (want == "") printf "%-18s %11d %13.1f %s (n=%d)\n", a[1], a[2], med, r, n
      else if (a[1] == want) printf "%d %.2f\n", a[2], (unit == "us") ? med / 1000 : med
      pv = a[1]; pn = a[2]; pm = med
    }
  }'
