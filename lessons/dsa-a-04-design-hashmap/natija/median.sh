#!/usr/bin/env bash
# natija/doubling.txt dagi 10 aylanishning medianasi: har n uchun vaqt medianasi va oldingi n ga nisbati.
# Ishlatish (papka ildizidan): bash natija/median.sh hujum   yoki   bash natija/median.sh seed
set -euo pipefail
v=${1:?hujum yoki seed}
awk -v v="$v" '$2==v {print $3, $4}' "$(dirname "$0")/doubling.txt" | sort -k1,1n -k2,2g |
awk '{n[$1]++; ms[$1, n[$1]] = $2}
END {
	printf "%8s %10s %7s\n", "n", "ms", "nisbat"
	cnt = 0
	for (k in n) keys[++cnt] = k + 0
	asort(keys)
	prev = 0
	for (i = 1; i <= cnt; i++) {
		k = keys[i]; c = n[k]
		m = (c % 2) ? ms[k, (c + 1) / 2] : (ms[k, c / 2] + ms[k, c / 2 + 1]) / 2
		if (prev == 0) printf "%8d %10.3f %7s\n", k, m, "-"
		else printf "%8d %10.3f %7.2f\n", k, m, m / prev
		prev = m
	}
}'
