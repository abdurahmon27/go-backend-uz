#!/usr/bin/env bash
# GB-9.03 videosidagi hamma buyruq va chiqish shu skript bilan olingan (natija: _video/chiqishlar.txt).
# Kerak: Docker (compose loyihasi gb903: Postgres 127.0.0.1:5593), goose
# (go install github.com/pressly/goose/v3/cmd/goose@v3.30.2), Go 1.27 (GOTOOLCHAIN=go1.27.4), curl, boʻsh 8794-port.
# Ishga tushirish (papka ildizidan): bash _video/chiqishlar.sh > _video/chiqishlar.txt 2>&1
#
# Videoda ikki terminal: 1 — ./api -port 8794 (log), 2 — buyruqlar. Skript API'ni fon jarayoni qiladi
# (log'i _video/ish/api.log). Videoda psql konteyner ichida -T'siz yoziladi; bu yerda -T: skriptda terminal yoʻq.
# Bosqichlar (videodagi tartib):
#   1. muammo   — kalitsiz mijoz: timeout → qayta urinish → ikki buyurtma, choy qoldigʻi ikki marta kamaydi
#   2. kalit    — -kalit: bitta UUID → bitta buyurtma; idempotency_keys qatori
#   3. curl     — oʻsha kalit, oʻsha body → oʻsha javob baytma-bayt; boshqa body → 422
#   4. xato     — -har-safar: har urinishda yangi kalit → yana ikki buyurtma
#   5. parallel — qulf.sql (choy qatori 3 s qulf) + -parallel: A kutadi → 201, B → 409
#   6. muddat   — kalitlar jadvali: tayyor — 24 soat
set -u
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 PATH="$HOME/go/bin:$PATH"
export DATABASE_URL=postgres://bozor:bozor-lab@localhost:5593/bozor
unset PORT HOST
w=_video/ish
rm -rf "$w" && mkdir -p "$w"
step() { printf '\n===== %s\n' "$*"; }
show() { printf '$ %s\n' "$*"; bash -c "$*"; }
# psqlc — videodagi «docker compose exec db psql -c '…'» (skriptda -T bilan)
psqlc() { printf "\$ docker compose exec db psql -c '%s'\n" "$1"; docker compose exec -T db psql -c "$1"; }

go version
docker compose up -d --wait db >/dev/null 2>&1
GOOSE_DRIVER=postgres GOOSE_DBSTRING=$DATABASE_URL GOOSE_MIGRATION_DIR=migrations goose up 2>&1 | tail -1
docker compose exec -T db psql -q -f /lab/seed.sql >/dev/null
go build -o "$w/api" ./cmd/api
"$w/api" -port 8794 >"$w/api.log" 2>&1 &
api=$!
trap 'kill $api 2>/dev/null' EXIT
for _ in $(seq 50); do curl -sf localhost:8794/health >/dev/null && break; sleep 0.1; done

step "1. muammo"
show "go run ./cmd/mijoz"
sleep 2 # proksi ushlagan birinchi javob ham tugasin
psqlc 'SELECT id, status FROM orders WHERE id > 42'
psqlc 'SELECT name, stock FROM products WHERE id = 3'

step "2. kalit"
show "go run ./cmd/mijoz -kalit"
sleep 2
psqlc 'SELECT id, status FROM orders WHERE id > 42'
psqlc 'SELECT name, stock FROM products WHERE id = 3'
psqlc 'SELECT user_id, key, status, response_code FROM idempotency_keys'

step "3. curl"
show "curl -s -c jar.txt --json '{\"email\":\"jasur@bozor.test\",\"password\":\"choy-non-qand-27\"}' localhost:8794/login; echo"
for q in 1 1 2; do
	show "curl -s -b jar.txt -H 'Idempotency-Key: \"choy-7\"' --json '{\"items\":[{\"product_id\":3,\"quantity\":$q}]}' localhost:8794/orders"
done
rm -f jar.txt

step "4. xato"
show "go run ./cmd/mijoz -kalit -har-safar"
sleep 2
psqlc 'SELECT id, status FROM orders WHERE id > 46'

step "5. parallel"
show "docker compose exec -T db psql -f /lab/qulf.sql > /dev/null & sleep 1; go run ./cmd/mijoz -kalit -parallel; wait"
psqlc 'SELECT id, status FROM orders WHERE id > 42'

step "6. muddat"
psqlc "SELECT key, status, expires_at - created_at AS muddat FROM idempotency_keys LIMIT 3"

step "7. bitta tx'da INSERT boʻlsa (faqat psql): B A tugashini kutadi"
( printf "BEGIN;\nINSERT INTO idempotency_keys (user_id, key, request_hash, claim, expires_at) VALUES (2, 'tajriba', '\\\\x00', 'A', now() + interval '1 minute');\nSELECT pg_sleep(3);\nCOMMIT;\n" | docker compose exec -T db psql -q >/dev/null ) &
a=$!
sleep 0.8
s0=$(date +%s%N)
docker compose exec -T db psql -c "INSERT INTO idempotency_keys (user_id, key, request_hash, claim, expires_at) VALUES (2, 'tajriba', '\\x01', 'B', now() + interval '1 minute') ON CONFLICT (user_id, key) DO NOTHING"
echo "B kutdi: $(( ($(date +%s%N) - s0) / 1000000 )) ms"
wait $a
docker compose exec -T db psql -qc "DELETE FROM idempotency_keys WHERE key = 'tajriba'"

step "api log: ishga tushish va POST /orders qatorlari (dur — nanosekund)"
grep 'ishga tushdi\|"path":"/orders"' "$w/api.log" | sed -E 's/"time":"[0-9-]+T([0-9:]+)\.[0-9]+\+05:00"/"time":"\1"/'

rm -rf "$w"   # API binary va log (17 MB) papkada qolmasin; kerakli qatorlar yuqorida
