#!/usr/bin/env bash
# natija/sanoq-all.txt dagi 10 aylanishning medianasi: har n uchun chaqiruvlar (deterministik),
# bitta fib(n) vaqtining medianasi, oldingi qatorga (n − 5) nisbati va memo chaqiruvlari.
# Ishlatish (papka ildizidan): bash natija/median.sh
set -euo pipefail
sort -k2,2n -k4,4g "$(dirname "$0")/sanoq-all.txt" |
awk '{n[$2]++; ms[$2, n[$2]] = $4; c[$2] = $3; m[$2] = $6}
END {
	printf "%4s %12s %10s %7s %6s\n", "n", "chaqiruv", "ms", "nisbat", "memo"
	cnt = 0
	for (k in n) keys[++cnt] = k + 0
	asort(keys)
	prev = 0
	for (i = 1; i <= cnt; i++) {
		k = keys[i]; q = n[k]
		md = (q % 2) ? ms[k, (q + 1) / 2] : (ms[k, q / 2] + ms[k, q / 2 + 1]) / 2
		if (prev == 0) printf "%4d %12d %10.3f %7s %6d\n", k, c[k], md, "-", m[k]
		else printf "%4d %12d %10.3f %7.2f %6d\n", k, c[k], md, md / prev, m[k]
		prev = md
	}
}'
