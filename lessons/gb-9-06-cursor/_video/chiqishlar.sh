#!/usr/bin/env bash
# GB-9.06 videosidagi hamma chiqishlar. Shu papkaning ildizida, Postgres koʻtarilgan holda:
#   docker compose up -d --wait db && cp .env.example .env   (PAROL → bozor-lab)
#   bash _video/chiqishlar.sh > _video/chiqishlar.txt
# Baza qaytadan tayyorlanadi (GB-9.05 holati: migratsiyalar 11-gacha + seed.sql, _video/tayyorla). ~3 daqiqa:
# 2 mln qator yoziladi. 1-qadam GB-9.05'ning API'sini (../gb-9-05-webhook/solution) shu bazada ishga tushiradi —
# «oldin» holatini oʻlchash uchun.
set -uo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=${GOTOOLCHAIN:-go1.27.4} CGO_ENABLED=0
set -a; . ./.env; set +a
export GOOSE_DRIVER=postgres GOOSE_DBSTRING=$DATABASE_URL GOOSE_MIGRATION_DIR=migrations
GOOSE=${GOOSE:-$(command -v goose || echo ~/go/bin/goose)}
go version; "$GOOSE" --version 2>&1 | tail -1; docker compose exec -T db psql -At -c 'SELECT version()'
go build ./... # kesh: keyingi go run'lar tez boshlansin
go run ./_video/tayyorla
TMP=$(mktemp -d)

sql() { echo "=> $*"; docker compose exec -T db psql -c "$*"; }
run() { echo "\$ $*"; "$@"; }
bg() { setsid "${@:2}" > "$1" 2>&1 & BG=$!; sleep 2; }
stop() { kill -INT -- "-$1" 2>/dev/null; wait "$1" 2>/dev/null; }

echo; echo '### 1. 00012 migratsiya va 2 mln buyurtma'
run "$GOOSE" up 2>&1 | sed 's/^[0-9/]* [0-9:]* /… /'
echo '$ docker compose exec db psql -v n=2000000 -f /lab/buyurtmalar.sql'
S=$(date +%s); docker compose exec -T db psql -v n=2000000 -f /lab/buyurtmalar.sql; echo "($(( $(date +%s) - S )) s)"

echo; echo '### 0. «oldin»: GB-9.05 API hamma buyurtmani bitta javobda (shu bazada)'
(cd ../gb-9-05-webhook/solution && go build -o "$TMP/api905" ./cmd/api)
PORT=8796 bg "$TMP/api905.log" "$TMP/api905"; A=$BG
curl -s -c "$TMP/a.txt" --json '{"email":"admin@bozor.test","password":"qovun-anjir-tut-uzum-31"}' localhost:8796/login > /dev/null
for _ in 1 2 3; do curl -s -b "$TMP/a.txt" -o /dev/null -w 'GET /admin/orders → %{http_code}, %{size_download} bayt, %{time_total} s\n' localhost:8796/admin/orders; done
stop $A

echo; echo '### 2. eng yangi buyurtmalar: 41 va 42 created_at bir xil (00012 vaqtidagi now())'
sql "SELECT id, created_at FROM orders ORDER BY created_at DESC, id DESC LIMIT 3;"
sql "SELECT count(*) FROM orders;"

echo; echo '### 3. OFFSET 500 000: EXPLAIN (ANALYZE, BUFFERS) — ikki marta, ikkinchisi (issiq kesh) videoda'
for _ in 1 2; do sql "EXPLAIN (ANALYZE, BUFFERS, COSTS OFF) SELECT * FROM orders ORDER BY created_at DESC, id DESC LIMIT 20 OFFSET 500000;"; done

echo; echo '### 4. OFFSET chuqurlik boʻyicha'
run go run ./cmd/olchov -usul offset

echo; echo '### 5. OFFSET sahifalar orasida yangi va oʻchirilgan buyurtma'
sql "SELECT id FROM orders ORDER BY created_at DESC, id DESC LIMIT 3 OFFSET 0;"
sql "INSERT INTO orders (user_id) VALUES (1) RETURNING id;"
sql "SELECT id FROM orders ORDER BY created_at DESC, id DESC LIMIT 3 OFFSET 3;"
NEW=$(docker compose exec -T db psql -At -c "SELECT max(id) FROM orders")
sql "DELETE FROM orders WHERE id = $NEW;"
sql "SELECT id FROM orders ORDER BY created_at DESC, id DESC LIMIT 3 OFFSET 6;"

echo; echo '### 6. xato: faqat created_at boʻyicha keyset — 41 tushib qoladi'
sql "SELECT id, created_at FROM orders ORDER BY created_at DESC LIMIT 1;"
T=$(docker compose exec -T db psql -At -c "SELECT created_at FROM orders ORDER BY created_at DESC LIMIT 1")
sql "SELECT id FROM orders WHERE created_at < '$T' ORDER BY created_at DESC LIMIT 1;"
sql "SELECT id FROM orders WHERE (created_at, id) < ('$T', 42) ORDER BY created_at DESC, id DESC LIMIT 1;"

echo; echo '### 7. keyset 500 000-qatordan keyin: EXPLAIN'
B=$(docker compose exec -T db psql -At -F "', " -c "SELECT created_at, id FROM orders ORDER BY created_at DESC, id DESC LIMIT 1 OFFSET 499999")
sql "SELECT created_at, id FROM orders ORDER BY created_at DESC, id DESC LIMIT 1 OFFSET 499999;"
for _ in 1 2; do sql "EXPLAIN (ANALYZE, BUFFERS, COSTS OFF) SELECT * FROM orders WHERE (created_at, id) < ('$B) ORDER BY created_at DESC, id DESC LIMIT 20;"; done

echo; echo '### 8. ikkala usul'
run go run ./cmd/olchov

echo; echo '### 9. API: sahifalar, next/prev, yangi buyurtma orada, buzuq cursor'
bg _video/api.txt go run ./cmd/api; A=$BG
sleep 2
run curl -s -c admin.txt --json '{"email":"admin@bozor.test","password":"qovun-anjir-tut-uzum-31"}' localhost:8806/login; echo
echo "\$ curl -s -b admin.txt 'localhost:8806/admin/orders?limit=3' | jq '.items[0], .next'"
curl -s -b admin.txt 'localhost:8806/admin/orders?limit=3' | jq '.items[0], .next'
echo "\$ curl -s -b admin.txt 'localhost:8806/admin/orders?limit=3' | jq -c '[.items[].id]'"
curl -s -b admin.txt 'localhost:8806/admin/orders?limit=3' | jq -c '[.items[].id]'
echo "\$ N=\$(curl -s -b admin.txt 'localhost:8806/admin/orders?limit=3' | jq -r .next)"
N=$(curl -s -b admin.txt 'localhost:8806/admin/orders?limit=3' | jq -r .next)
echo "\$ echo \$N"; echo "$N"
sql "INSERT INTO orders (user_id) VALUES (2) RETURNING id;"
echo "\$ curl -s -b admin.txt \"localhost:8806\$N\" | jq -c '[.items[].id], .prev'"
curl -s -b admin.txt "localhost:8806$N" | jq -c '[.items[].id], .prev'
P=$(curl -s -b admin.txt "localhost:8806$N" | jq -r .prev)
echo "\$ curl -s -b admin.txt \"localhost:8806\$P\" | jq -c '[.items[].id], .prev'   # P = .prev"
curl -s -b admin.txt "localhost:8806$P" | jq -c '[.items[].id], .prev'
echo "\$ curl -s -b admin.txt 'localhost:8806/admin/orders?cursor=bozor'"
curl -s -b admin.txt 'localhost:8806/admin/orders?cursor=bozor'
stop $A; echo '--- api.txt'; cat _video/api.txt

echo; echo '### 10. jami soni qimmat: count(*) va taxmin'
docker compose exec -T db psql -c '\timing on' -c 'SELECT count(*) FROM orders;' -c "SELECT reltuples::bigint FROM pg_class WHERE relname = 'orders';"
docker compose exec -T db psql -c '\timing on' -c 'SELECT count(*) FROM orders;' -c "SELECT reltuples::bigint FROM pg_class WHERE relname = 'orders';"

echo; echo '### 11. vazifa: starter'
go test ./... 2>&1 | grep -v '^ok\|no test files' | head -30
rm -rf "$TMP" admin.txt
