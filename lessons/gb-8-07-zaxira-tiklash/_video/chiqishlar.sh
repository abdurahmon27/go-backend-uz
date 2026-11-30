#!/usr/bin/env bash
# GB-8.07 videosidagi hamma buyruq va chiqish shu skript bilan olingan (natija: _video/chiqishlar.txt).
# Kerak: Docker (compose loyihasi gb807: Postgres 127.0.0.1:5587, tiklash 127.0.0.1:5687), goose
# (go install github.com/pressly/goose/v3/cmd/goose@v3.30.2), Go 1.27 (GOTOOLCHAIN=go1.27.4), systemd-analyze.
# Ishga tushirish: papkaning ildizidan: bash _video/chiqishlar.sh > _video/chiqishlar.txt 2>&1
# Oxirida konteynerlar va volume'lar oʻchiriladi (docker compose down -v), zaxira/ ham.
set -u
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 PATH="$HOME/go/bin:$PATH"
step() { printf '\n===== %s\n' "$*"; }
show() { printf '$ %s\n' "$*"; bash -c "$*"; }

step "0. muhit"
go version
docker version --format 'Docker Engine {{.Server.Version}}'
docker compose version
systemd-analyze --version | head -1

step "1. laboratoriya: toza boshlash"
docker compose down -v --remove-orphans >/dev/null 2>&1
rm -rf zaxira
docker compose up -d --wait db tiklash 2>&1 | tail -2
docker compose exec -T db psql -tAc 'SELECT version()'
cp .env.example .env && sed -i 's/PAROL/bozor-lab/' .env
set -a; . ./.env; set +a
GOOSE_DRIVER=postgres GOOSE_DBSTRING=$DATABASE_URL GOOSE_MIGRATION_DIR=migrations goose up 2>&1 | tail -1
docker compose exec -T db psql -q -f /lab/seed.sql
show 'docker compose exec db psql -f /lab/kop.sql'
docker compose exec -T db psql -tAc "SELECT pg_size_pretty(pg_database_size('bozor'))"

step "2. pg_dump: oddiy SQL va custom format"
show 'mkdir zaxira'
show 'docker compose exec -T db pg_dump bozor > zaxira/bozor.sql'
show 'command ls -lh zaxira'
show "grep -n -e 'CREATE TABLE public.orders' -e 'orders OWNER' -e 'COPY public.orders' zaxira/bozor.sql"
show 'docker compose exec -T db pg_dump -Fc bozor > zaxira/bozor.dump'
show 'command ls -lh zaxira'
show 'head -c 5 zaxira/bozor.dump; echo'

step "2b. statistika: PostgreSQL 18 pg_dump standart holda planner statistikasini olmaydi (README: ANALYZE)"
show "docker compose exec -T db pg_dump bozor | grep -c 'pg_restore_relation_stats' ; true"
show "docker compose exec -T db pg_dump --statistics bozor | grep -c 'pg_restore_relation_stats'"

step "3. yangi serverga tiklash: rol yoʻq"
show 'docker compose exec -T tiklash createdb bozor'
show 'docker compose exec -T tiklash pg_restore -d bozor < zaxira/bozor.dump; echo "kod: $?"'
show "docker compose exec -T tiklash psql -d bozor -c '\\dt'"

step "4. ilova tiklangan bazaga ulanadimi?"
go build ./cmd/api
show 'DATABASE_URL=$TIKLASH_URL ./api -port 8797; echo "kod: $?"'

step "5. -1 (--single-transaction): hammasi yoki hech narsa"
show 'docker compose exec -T tiklash dropdb bozor'
show 'docker compose exec -T tiklash createdb bozor'
show 'docker compose exec -T tiklash pg_restore -1 -d bozor < zaxira/bozor.dump; echo "kod: $?"'
show "docker compose exec -T tiklash psql -d bozor -c '\\dt'"

step "6. rollar: pg_dumpall --roles-only"
show 'docker compose exec -T db pg_dumpall --roles-only > zaxira/roles.sql'
show "grep ROLE zaxira/roles.sql | cut -c1-90"
show 'docker compose exec -T tiklash psql < zaxira/roles.sql'

step "7. tiklash, vaqt bilan"
show 'time docker compose exec -T tiklash pg_restore -1 -d bozor < zaxira/bozor.dump; echo "kod: $?"'

step "8. isbot: tekshir, maʼlum buyurtma, ilova"
show 'go run ./cmd/tekshir'
echo "kod: $?"
show "docker compose exec -T tiklash psql -d bozor -c 'SELECT order_id, sum(quantity * unit_price) FROM order_items WHERE order_id = 42 GROUP BY order_id'"
show "docker compose exec -T db psql -c 'SELECT order_id, sum(quantity * unit_price) FROM order_items WHERE order_id = 42 GROUP BY order_id'"
DATABASE_URL=$TIKLASH_URL ./api -port 8797 > /tmp/gb807-api.log 2>&1 & echo $! > /tmp/gb807-api.pid
for i in $(seq 50); do curl -s -o /dev/null localhost:8797/health && break; sleep 0.1; done
show 'curl -sS localhost:8797/products/4' # skriptda -sS: chiqish terminal emas, progress chiqmasin
kill "$(cat /tmp/gb807-api.pid)"; sleep 0.5
cut -c1-160 /tmp/gb807-api.log; rm -f /tmp/gb807-api.log /tmp/gb807-api.pid

step "8b. tekshir: yarim tiklash (vazifa holati) — orders jadvali yoʻq"
docker compose exec -T tiklash psql -q -d bozor -c 'DROP TABLE order_items; DROP TABLE orders' < /dev/null
show 'go run ./cmd/tekshir'
echo "kod: $?"
show 'cd solution && go run ./cmd/tekshir'

step "8c. kesilgan arxiv: pg_restore -l oʻtkazadi, pg_restore -f /dev/null ushlaydi (README)"
head -c 1500000 zaxira/bozor.dump > zaxira/kesilgan.dump
show 'docker compose exec -T db pg_restore -l < zaxira/kesilgan.dump > /dev/null; echo "kod: $?"'
show 'docker compose exec -T db pg_restore -f /dev/null < zaxira/kesilgan.dump; echo "kod: $?"'
rm -f zaxira/kesilgan.dump

step "9. zaxira.sh va saqlash muddati"
rm -f zaxira/bozor.sql zaxira/bozor.dump zaxira/roles.sql
touch -d '20 days ago' zaxira/2026-11-10_0300-bozor.dump zaxira/2026-11-10_0300-roles.sql
show 'command ls zaxira'
show './zaxira.sh && command ls -l zaxira'

step "10. systemd: jadval"
show "systemd-analyze calendar '*-*-* 03:00:00'"

step "11. tozalash"
rm -f api .env
rm -rf zaxira
docker compose down -v 2>&1 | tail -1
