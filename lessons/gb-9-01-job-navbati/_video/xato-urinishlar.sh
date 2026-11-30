#!/usr/bin/env bash
# GB-9.01: qulfsiz SELECT (xato versiya) bilan 200 job, ikki worker — necha job ikki marta olinadi? N marta takrorlaydi.
# Ishga tushirish (papka ildizidan, Postgres ishlab turganda, migratsiyalar qoʻllangan):
#   bash _video/xato-urinishlar.sh 6 > _video/xato-urinishlar.txt 2>&1
set -u
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 DATABASE_URL=postgres://bozor:bozor-lab@localhost:5591/bozor
n=${1:-6}
w=$(mktemp -d)
cp internal/jobs/jobs.go "$w/asl"
python3 - <<'PY'
p='internal/jobs/jobs.go'; s=open(p).read()
a='''		ORDER BY id LIMIT 1
		FOR UPDATE SKIP LOCKED`, lease)'''
assert a in s; open(p,'w').write(s.replace(a, '''		ORDER BY id LIMIT 1`, lease)'''))
PY
go build -o "$w/worker-xato" ./cmd/worker; rc=$?
cp "$w/asl" internal/jobs/jobs.go
[ $rc = 0 ] || exit 1
psql_() { docker compose exec -T db psql "$@"; }
for i in $(seq "$n"); do
	psql_ -qc 'TRUNCATE jobs' && psql_ -q -v n=200 -f /lab/navbat.sql
	"$w/worker-xato" -nom A -ish 50ms >"$w/a.log" 2>&1 &
	pa=$!
	"$w/worker-xato" -nom B -ish 50ms >"$w/b.log" 2>&1 &
	pb=$!
	for _ in $(seq 600); do
		[ "$(psql_ -tAc "SELECT count(*) FROM jobs WHERE status <> 'bajarildi'")" = 0 ] && break
		sleep 0.1
	done
	kill -INT $pa $pb; wait $pa $pb
	echo "$i-urinish: ikki marta olingan $(psql_ -tAc 'SELECT count(*) FROM jobs WHERE attempts = 2'), bajarilmagan $(psql_ -tAc "SELECT count(*) FROM jobs WHERE status <> 'bajarildi'"), chek $(cat "$w/a.log" "$w/b.log" | grep -c 'chek yuborildi')"
done
rm -rf "$w"
