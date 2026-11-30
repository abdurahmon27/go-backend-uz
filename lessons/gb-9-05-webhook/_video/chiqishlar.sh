#!/usr/bin/env bash
# GB-9.05 videosidagi hamma chiqishlar. Shu papkaning ildizida, Postgres koʻtarilgan holda:
#   docker compose up -d --wait db && cp .env.example .env   (PAROL → bozor-lab)
#   bash _video/chiqishlar.sh > _video/chiqishlar.txt
# Baza qaytadan tayyorlanadi (migratsiyalar + seed.sql, _video/tayyorla). API, worker, yetkazish va relay fonda
# ishlaydi, ularning chiqishi _video/*.txt'ga yoziladi. Ctrl+C oʻrniga butun jarayon guruhiga SIGINT yuboriladi
# (terminal ham shunday qiladi). Skript ~7 daqiqa ishlaydi: ushlangan soʻrov vaqt oynasidan (5 daqiqa) chiqishini
# haqiqatan kutadi.
set -uo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=${GOTOOLCHAIN:-go1.27.4} CGO_ENABLED=0
set -a; . ./.env; set +a
go version
go build ./... # kesh: keyingi go run'lar tez boshlansin
go run ./_video/tayyorla
rm -f ushlangan.http soxta.http

sql() { echo "\$ docker compose exec db psql $*"; docker compose exec -T db psql "$@"; }
bg() { # bg <log fayl> <go run argumentlari…>: alohida jarayon guruhida, Ctrl+C = stop
  setsid go run "${@:2}" > "$1" 2>&1 &
  BG=$!
  sleep 2
}
stop() { kill -INT -- "-$1" 2>/dev/null; wait "$1" 2>/dev/null; }
run() { echo "\$ $*"; "$@"; }

echo; echo '### 1. bozor API (1-terminal)'
bg _video/api.txt ./cmd/api; A=$BG

echo; echo '### 2. toʻlov provayderi: imzolangan webhook, soʻrov faylga ham yoziladi'
run go run ./cmd/tolov -buyurtma 42 -summa 6000000 -id tolov_1 -saqla ushlangan.http
CAPTURED=$(date +%s)
echo '$ cat ushlangan.http'; cat ushlangan.http

echo; echo '### 3. ushlangan soʻrovda bitta boʻshliq koʻchdi (JSON maʼnosi oʻsha, uzunligi oʻsha), qayta yuborish'
echo "\$ sed 's/\"order_id\": 42,/\"order_id\":42 ,/' ushlangan.http > soxta.http"
sed 's/"order_id": 42,/"order_id":42 ,/' ushlangan.http > soxta.http
run grep order_id soxta.http
run go run ./cmd/tolov -qayta soxta.http

echo; echo '### 4. ushlangan soʻrov oʻzgarmay, darhol qayta'
run go run ./cmd/tolov -qayta ushlangan.http

echo; echo '### 5. xato: JSON → map → JSON, keyin imzo'
run go run ./cmd/qaytakod ushlangan.http

echo; echo '### 6. worker: tolov job'
bg _video/worker.txt ./cmd/worker; W=$BG
sleep 2
stop $W; cat _video/worker.txt
sql -c 'SELECT id, status FROM orders ORDER BY id'
sql -c 'SELECT id, kind, status FROM jobs'

echo; echo '### 7. chiquvchi: yetkazish (imzo bilan), soxta event curl bilan'
bg _video/yetkazish-1.txt ./cmd/yetkazish; Y=$BG
echo "\$ curl -s --json '{\"id\":99,\"type\":\"order.created\",\"order_id\":41,\"payload\":{\"note\":\"soxta manzil\"}}' localhost:8797/events"
curl -s --json '{"id":99,"type":"order.created","order_id":41,"payload":{"note":"soxta manzil"}}' localhost:8797/events

echo; echo '### 8. relay imzolab yuboradi'
run go run ./cmd/dualwrite -yol outbox
bg _video/relay-1.txt ./cmd/relay; R=$BG
stop $R; cat _video/relay-1.txt

echo; echo '### 9. yetkazish oʻchiq: relay backoff bilan kutadi, keyin yetkazadi'
stop $Y; echo '--- yetkazish-1'; cat _video/yetkazish-1.txt
run go run ./cmd/dualwrite -yol outbox
bg _video/relay-2.txt ./cmd/relay; R=$BG
sleep 7
bg _video/yetkazish-2.txt ./cmd/yetkazish; Y=$BG
# relay keyingi urinishini oʻz vaqtida qiladi (full jitter: kutish tasodifiy) — yetkazilguncha kutamiz (koʻpi 60 s)
for _ in $(seq 60); do grep -q 'event yuborildi' _video/relay-2.txt && break; sleep 1; done
sleep 1
stop $R; echo '--- relay-2'; cat _video/relay-2.txt
stop $Y; echo '--- yetkazish-2'; cat _video/yetkazish-2.txt

echo; echo '### 10. rotatsiya: yetkazish faqat YANGI secret bilan, relay ikkalasi bilan'
echo '$ YETKAZISH_WEBHOOK_SECRET=$YETKAZISH_SECRET_YANGI go run ./cmd/yetkazish'
YETKAZISH_WEBHOOK_SECRET=$YETKAZISH_SECRET_YANGI bg _video/yetkazish-3.txt ./cmd/yetkazish; Y=$BG
run go run ./cmd/dualwrite -yol outbox
echo '$ YETKAZISH_WEBHOOK_SECRET="$YETKAZISH_SECRET_YANGI $YETKAZISH_WEBHOOK_SECRET" go run ./cmd/relay'
YETKAZISH_WEBHOOK_SECRET="$YETKAZISH_SECRET_YANGI $YETKAZISH_WEBHOOK_SECRET" bg _video/relay-3.txt ./cmd/relay; R=$BG
stop $R; echo '--- relay-3'; cat _video/relay-3.txt
echo '--- faqat eski secret bilan relay (rotatsiyadan oldingi relay):'
run go run ./cmd/dualwrite -yol outbox
bg _video/relay-4.txt ./cmd/relay; R=$BG
sleep 1
stop $R; echo '--- relay-4'; cat _video/relay-4.txt
stop $Y; echo '--- yetkazish-3'; cat _video/yetkazish-3.txt

echo; echo '### 11. ushlangan soʻrov vaqt oynasidan keyin (≥ 6 daqiqa)'
left=$(( CAPTURED + 362 - $(date +%s) ))
if (( left > 0 )); then sleep "$left"; fi
run go run ./cmd/tolov -qayta ushlangan.http
sql -c 'SELECT id FROM processed_webhooks'

stop $A; echo '--- api'; cat _video/api.txt
