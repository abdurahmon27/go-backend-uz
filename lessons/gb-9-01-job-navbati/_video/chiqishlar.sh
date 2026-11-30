#!/usr/bin/env bash
# GB-9.01 videosidagi hamma buyruq va chiqish shu skript bilan olingan (natija: _video/chiqishlar.txt).
# Kerak: Docker (compose loyihasi gb901: Postgres 127.0.0.1:5591), goose
# (go install github.com/pressly/goose/v3/cmd/goose@v3.30.2), Go 1.27 (GOTOOLCHAIN=go1.27.4), curl, python3,
# boʻsh 8791-port. Ishga tushirish (papka ildizidan): bash _video/chiqishlar.sh > _video/chiqishlar.txt 2>&1
# Oxirida jarayonlar, konteynerlar va volume'lar oʻchiriladi (docker compose down -v).
#
# Videoda ikki-uch terminal: 1 — api yoki worker (log), 2 — worker, 3 — buyruqlar (buyurtma.sh, pkill, psql).
# Skript ularni fon jarayonlari bilan takrorlaydi; har jarayonning log'i alohida faylda (_video/ish/*.log).
# Bosqichlar (videodagi tartib):
#   1. eski   — GB-8.07'ning API'si (../gb-8-07-zaxira-tiklash/solution): chek goroutine'da; kill -9 → chek yoʻq
#   2. jobs   — goose up (00008_jobs.sql), yangi API: buyurtma + job bitta transaction'da; kill -9 → job bazada
#   3. qulf   — ikki psql seansi: FOR UPDATE SKIP LOCKED (sessions.py)
#   4. ikki   — 200 job, ikki worker (A, B): har job bir marta
#   5. xato   — SKIP LOCKED'siz (qulfsiz SELECT): job'lar ikki marta
#   6. oʻlim  — worker B job'ni oldi va kill -9; lease (10 s) tugagach worker A oladi, attempts 2
#   7. vazifa — go test: starter yiqiladi, solution oʻtadi
set -u
set -m
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 PATH="$HOME/go/bin:$PATH"
export DATABASE_URL=postgres://bozor:bozor-lab@localhost:5591/bozor
unset PORT HOST
w=_video/ish
rm -rf "$w" && mkdir -p "$w"
step() { printf '\n===== %s\n' "$*"; }
show() { printf '$ %s\n' "$*"; bash -c "$*"; }
psql_() { docker compose exec -T db psql "$@"; }
# t — log qatoridagi vaqtni soniyagacha qisqartiradi (2026-11-30T10:19:32.702459389+05:00 → 10:19:32)
t() { sed -E 's/"time":"[0-9-]+T([0-9:]+)\.[0-9]+\+05:00"/"time":"\1"/'; }
# kutish: hamma job bajarilguncha (eng koʻpi 60 s)
drain() {
	for _ in $(seq 600); do
		n=$(psql_ -tAc "SELECT count(*) FROM jobs WHERE status <> 'bajarildi'")
		[ "$n" = 0 ] && return 0
		sleep 0.1
	done
	echo "job'lar tugamadi: $n"
}

step "0. muhit"
go version
docker version --format 'Docker Engine {{.Server.Version}}'
docker compose version
if ss -ltn | grep -q ':8791 '; then echo "8791 band"; exit 1; fi
docker compose down -v --remove-orphans >/dev/null 2>&1
docker compose up -d --wait db 2>&1 | tail -1
psql_ -tAc 'SELECT version()'
# GB-8.07'dagi holat: 7 ta migratsiya (jobs jadvali hali yoʻq)
GOOSE_DRIVER=postgres GOOSE_DBSTRING=$DATABASE_URL GOOSE_MIGRATION_DIR=../gb-8-07-zaxira-tiklash/solution/migrations goose up 2>&1 | tail -1
psql_ -q <../gb-8-07-zaxira-tiklash/solution/seed.sql   # GB-8.07'ning seed'i (bizniki jobs'ni ham tozalaydi)
# goose: GB-5.06'dagi muhit oʻzgaruvchilari (videoda «goose up»)
export GOOSE_DRIVER=postgres GOOSE_DBSTRING=$DATABASE_URL GOOSE_MIGRATION_DIR=migrations

step "1. eski: chek goroutine'da (GB-8.03), kill -9"
(cd ../gb-8-07-zaxira-tiklash/solution && go build -o "$OLDPWD/api" ./cmd/api) || exit 1
(./api -port 8791 >"$w/api-eski.log" 2>&1; echo "kod: $?" >>"$w/api-eski.log") &
for _ in $(seq 100); do ss -ltn | grep -q ':8791 ' && break; sleep 0.1; done
show './buyurtma.sh 8791 && pkill -9 -x api'
sleep 3
echo '--- 1-terminal (./api -port 8791; echo "kod: $?"):'
t <"$w/api-eski.log"
show "docker compose exec db psql -c 'SELECT id, status FROM orders ORDER BY id DESC LIMIT 1'"

step "2. jobs jadvali: goose up, yangi API"
show 'goose up'
go build ./cmd/api && go build ./cmd/worker || exit 1
(./api -port 8791 >"$w/api.log" 2>&1; echo "kod: $?" >>"$w/api.log") &
for _ in $(seq 100); do ss -ltn | grep -q ':8791 ' && break; sleep 0.1; done
show './buyurtma.sh 8791 && pkill -9 -x api'
sleep 1
echo '--- 1-terminal:'
t <"$w/api.log"
show "docker compose exec db psql -c 'SELECT id, kind, payload, status, attempts FROM jobs'"

step "3. ikki psql seansi: FOR UPDATE SKIP LOCKED"
show 'docker compose exec db psql -v n=200 -f /lab/navbat.sql'
python3 _video/sessions.py

step "4. ikki worker: A va B"
start=$(date +%s.%N)
./worker -nom A -ish 50ms >"$w/a.log" 2>&1 &
pa=$!
./worker -nom B -ish 50ms >"$w/b.log" 2>&1 &
pb=$!
drain
echo "201 job: $(awk -v a="$start" -v b="$(date +%s.%N)" 'BEGIN{printf "%.1f", b-a}') s"
kill -INT $pa $pb; wait $pa $pb
echo '--- 1-terminal (./worker -nom A -ish 50ms): boshi va oxiri'
head -3 "$w/a.log" | t; echo …; tail -3 "$w/a.log" | t
echo '--- 2-terminal (./worker -nom B -ish 50ms): boshi va oxiri'
head -3 "$w/b.log" | t; echo …; tail -3 "$w/b.log" | t
show "docker compose exec db psql -c 'SELECT locked_by, status, attempts, count(*) FROM jobs GROUP BY locked_by, status, attempts ORDER BY locked_by'"
echo "chek yuborildi: A $(grep -c 'chek yuborildi' "$w/a.log"), B $(grep -c 'chek yuborildi' "$w/b.log")"

step "5. xato: SKIP LOCKED'siz — qulfsiz SELECT"
cp internal/jobs/jobs.go "$w/jobs.go.asl"
python3 - <<'PY'
p='internal/jobs/jobs.go'; s=open(p).read()
a='''		ORDER BY id LIMIT 1
		FOR UPDATE SKIP LOCKED`, lease)'''
assert a in s; open(p,'w').write(s.replace(a, '''		ORDER BY id LIMIT 1`, lease)'''))
PY
go build -o "$w/worker-xato" ./cmd/worker; rc=$?
cp "$w/jobs.go.asl" internal/jobs/jobs.go
[ $rc = 0 ] || exit 1
show "docker compose exec db psql -c 'TRUNCATE jobs'"
show 'docker compose exec db psql -v n=200 -f /lab/navbat.sql'
"$w/worker-xato" -nom A -ish 50ms >"$w/xa.log" 2>&1 &
pa=$!
"$w/worker-xato" -nom B -ish 50ms >"$w/xb.log" 2>&1 &
pb=$!
drain
kill -INT $pa $pb; wait $pa $pb
show "docker compose exec db psql -c 'SELECT locked_by, status, attempts, count(*) FROM jobs GROUP BY locked_by, status, attempts ORDER BY locked_by, attempts'"
echo "chek yuborildi: A $(grep -c 'chek yuborildi' "$w/xa.log"), B $(grep -c 'chek yuborildi' "$w/xb.log") (200 job)"
echo '--- xato versiya, A: boshi'; head -4 "$w/xa.log" | t
echo '--- xato versiya, B: boshi'; head -4 "$w/xb.log" | t

step "6. worker oʻldi: lease"
show "docker compose exec db psql -c 'TRUNCATE jobs'"
(./worker -nom B -lease 10s >"$w/ob.log" 2>&1; echo "kod: $?" >>"$w/ob.log") &
sleep 1
show 'docker compose exec db psql -v n=1 -f /lab/navbat.sql && sleep 1.5 && pkill -9 -x worker'
sleep 0.5
echo '--- 1-terminal (./worker -nom B -lease 10s; echo "kod: $?"):'
t <"$w/ob.log"
show "docker compose exec db psql -c 'SELECT id, status, attempts, locked_by FROM jobs'"
./worker -nom A -lease 10s >"$w/oa.log" 2>&1 &
pa=$!
drain
sleep 0.2
kill -INT $pa; wait $pa
echo '--- 1-terminal (./worker -nom A -lease 10s):'
t <"$w/oa.log"
show "docker compose exec db psql -c 'SELECT id, status, attempts, locked_by FROM jobs'"

step "7. vazifa: go test"
show 'go test ./internal/jobs; echo "kod: $?"'
show 'cd solution && go test ./internal/jobs'

step "8. tozalash"
rm -f api worker
docker compose down -v 2>&1 | tail -1
