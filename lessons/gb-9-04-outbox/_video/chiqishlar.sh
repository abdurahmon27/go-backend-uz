#!/usr/bin/env bash
# GB-9.04 videosidagi hamma chiqishlar. Shu papkaning ildizida, Postgres koʻtarilgan holda:
#   docker compose up -d --wait db && cp .env.example .env   (PAROL → bozor-lab)
#   bash _video/chiqishlar.sh > _video/chiqishlar.txt
# Baza qaytadan tayyorlanadi (migratsiyalar + seed.sql, _video/tayyorla). Yetkazish servisi fonda ishlaydi, uning
# chiqishi _video/yetkazish-*.txt'ga yoziladi. Ctrl+C oʻrniga butun jarayon guruhiga SIGINT yuboriladi (terminal ham
# shunday qiladi).
set -uo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=${GOTOOLCHAIN:-go1.27.4} CGO_ENABLED=0
set -a; . ./.env; set +a
go version
go build ./... # kesh: keyingi go run'lar tez boshlansin
go run ./_video/tayyorla

sql() { echo "\$ docker compose exec db psql $*"; docker compose exec -T db psql "$@"; }
holat() { sql -v id="$1" -f /lab/holat.sql; }
bg() { # bg <log fayl> <go run argumentlari…>: alohida jarayon guruhida, Ctrl+C = stop
  setsid go run "${@:2}" > "$1" 2>&1 &
  BG=$!
  sleep 2
}
stop() { kill -INT -- "-$1" 2>/dev/null; wait "$1" 2>/dev/null; }
run() { echo "\$ $*"; "$@"; echo "kod: $?"; }

echo; echo '### 1. yetkazish, dedup oʻchiq'
bg _video/yetkazish-1.txt ./cmd/yetkazish -dedup=false; Y=$BG

echo; echo '### 2. commit → publish, orasida SIGKILL'
run go run ./cmd/dualwrite -yol commit-publish -oldir
holat 43

echo; echo '### 3. publish → commit, orasida SIGKILL'
run go run ./cmd/dualwrite -yol publish-commit -oldir
sleep 0.5
holat 44

echo; echo '### 4. outbox, COMMIT dan keyin SIGKILL'
run go run ./cmd/dualwrite -yol outbox -oldir
sql -c 'SELECT id, order_id, type, sent_at FROM outbox'

echo; echo '### 5. relay'
bg _video/relay-1.txt ./cmd/relay; R=$BG
stop $R; cat _video/relay-1.txt
holat 45

echo; echo '### 6. relay -oldir: POST dan keyin, COMMIT dan oldin'
run go run ./cmd/dualwrite -yol outbox
run go run ./cmd/relay -oldir
sql -c 'SELECT id, order_id, sent_at FROM outbox WHERE id = 2'
bg _video/relay-2.txt ./cmd/relay; R=$BG
stop $R; cat _video/relay-2.txt
holat 46
stop $Y; echo '--- yetkazish-1'; cat _video/yetkazish-1.txt

echo; echo '### 7. yetkazish dedup bilan, oʻsha holat'
bg _video/yetkazish-2.txt ./cmd/yetkazish; Y=$BG
run go run ./cmd/dualwrite -yol outbox
run go run ./cmd/relay -oldir
bg _video/relay-3.txt ./cmd/relay; R=$BG
stop $R; cat _video/relay-3.txt
holat 47
sql -c 'SELECT event_id FROM processed_events ORDER BY event_id'

echo; echo '### 8. kechikish: -listen=false (har 1 s) va -listen'
for l in false true; do
  bg "_video/relay-listen-$l.txt" ./cmd/relay -listen=$l; R=$BG
  for i in 1 2 3 4 5; do go run ./cmd/dualwrite -yol outbox > /dev/null; sleep 0.$((RANDOM % 9 + 1)); done
  sleep 1.5
  stop $R; echo "--- relay -listen=$l"; cat "_video/relay-listen-$l.txt"
done
stop $Y; echo '--- yetkazish-2'; cat _video/yetkazish-2.txt

echo; echo '### 9. tozalash'
sql -c "SELECT count(*) FILTER (WHERE sent_at IS NOT NULL) AS yuborilgan, count(*) FILTER (WHERE sent_at IS NULL) AS kutmoqda FROM outbox"
