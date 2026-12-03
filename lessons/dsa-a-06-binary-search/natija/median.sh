#!/usr/bin/env bash
# natija/"$f" (go test -bench xom qatorlari) → har versiya va n uchun mediana ns/op.
#   bash natija/median.sh binary   → grafik uchun "n ns" qatorlari
#   bash natija/median.sh          → jadval: versiya n mediana_ns nisbat T(n)/T(n/2) farq T(n)−T(n/2)
set -euo pipefail
cd "$(dirname "$0")"
f=${DOUBLING:-doubling.txt}
grep '^BenchmarkDoubling/' "$f" |
	sed -E 's|^BenchmarkDoubling/impl=([a-z]+)/n=([0-9]+)(-[0-9]+)?[[:space:]]+[0-9]+[[:space:]]+([0-9.]+) ns/op.*|\1 \2 \4|' |
	sort -k1,1 -k2,2n -k3,3g | awk -v want="${1:-}" '
  { k = $1 " " $2; c[k]++; v[k, c[k]] = $3; if (!(k in seen)) { seen[k] = 1; order[++m] = k } }
  END {
    for (i = 1; i <= m; i++) {
      k = order[i]; n = c[k]; split(k, a, " ")
      med = (n % 2) ? v[k, (n + 1) / 2] : (v[k, n / 2] + v[k, n / 2 + 1]) / 2
      r = (a[1] == pv && a[2] == 2 * pn) ? sprintf("%.2f %+.1f", med / pm, med - pm) : "- -"
      if (want == "") printf "%-6s %9d %11.1f %s\n", a[1], a[2], med, r
      else if (a[1] == want) print a[2], med
      pv = a[1]; pn = a[2]; pm = med
    }
  }'
