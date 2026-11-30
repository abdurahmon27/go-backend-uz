#!/bin/sh
# _video/chiqishlar.sh — GB-8.08 videosidagi hamma buyruqni toza nusxada, ketma-ket ishga tushiradi va chiqishlarini
# chiqishlar.txt'ga yozadi. Laboratoriya VPS'i (lab/vps.sh, GB-8.06) yaratiladi va oxirida oʻchiriladi.
# HAQIQIY SERVER EMAS: VPS — shu kompyuterdagi Debian konteyneri, domen bozor.test faqat curl --resolve orqali.
# Talab: Docker, ssh/scp, git, curl, Go. Ishlatish:
#   sh _video/chiqishlar.sh 2>&1 | sed "s/$(id -un)@$(hostname)/…/" | sed -E 's/(__Host-session=)[A-Za-z0-9_-]+/\1…/g' > _video/chiqishlar.txt
# (ikkinchi sed curl -v chiqishidagi session tokenini yashiradi: laboratoriya oʻchirilgan, lekin token faylda qolmasin)
#
# Commit'lar videodagi tartibda: A «bozor: v1 nomzodi» (realIP ulanmagan, serverda TRUSTED_PROXY yoʻq) →
# B «Caddy ortida mijoz IP'si» → C «release: v1.0.0» (CHANGELOG.md) + teg v1.0.0. Papkadagi kod — C holati.
set -u
L=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
W=$T/bozor
mkdir -p "$W"
rsync -a --exclude solution --exclude _video --exclude README.md --exclude TASK.md "$L/" "$W/"
cp "$L/solution/cmd/smoke/smoke.go" "$W/cmd/smoke/smoke.go" # vazifaning javobi: videoda smoke ishlab turgan stack'da
cd "$W" || exit 1
export GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0
export GIT_AUTHOR_NAME=bozor GIT_AUTHOR_EMAIL=bozor@bozor.test GIT_COMMITTER_NAME=bozor GIT_COMMITTER_EMAIL=bozor@bozor.test

run() { printf '\n$ %s\n' "$*"; sh -c "$*" 2>&1; echo "[kod $?]"; }
srv() { printf '\ndeploy@bozor-vps:/opt/bozor$ %s\n' "$*"; ssh -F lab/ssh_config vps "cd /opt/bozor && $*" 2>&1; echo "[kod $?]"; }
commit() { GIT_AUTHOR_DATE="$1" GIT_COMMITTER_DATE="$1" git commit -q -m "$2"; }

echo "# $(date -u +%FT%TZ) · $(go version) · docker $(docker version --format '{{.Server.Version}}') · $(ssh -V 2>&1) · $(curl --version | head -1 | cut -d' ' -f1-2) · $(jq --version)"

# Commit A: realIP ulanmagan, serverdagi compose'da TRUSTED_PROXY yoʻq, CHANGELOG yoʻq
mv CHANGELOG.md "$T/CHANGELOG.md"
cp cmd/api/main.go "$T/main.go"; cp deploy/compose.yaml "$T/compose.yaml"
sed -i 's|^\tsrv.Handler = realIP(cfg.trustedProxy, stat.count(srv.Handler)).*|\tsrv.Handler = stat.count(srv.Handler)|' cmd/api/main.go
sed -i '/TRUSTED_PROXY: /d' deploy/compose.yaml
git init -q && git add -A && commit '2026-11-30T09:00:00+05:00' "bozor: v1 nomzodi"

# 0. Laboratoriya (GB-8.06 tartibida; videoda faqat natija koʻrsatiladi)
run "ssh-keygen -q -t ed25519 -f lab/deploy_key -N ''"
run "./lab/vps.sh"
run "ssh -F lab/ssh_config root@vps hostname"
run "ssh -F lab/ssh_config root@vps sh < deploy/server-tayyor.sh"
run "scp -F lab/ssh_config deploy/compose.yaml deploy/Caddyfile deploy/app-rol.sql deploy/yangilash.sh vps:/opt/bozor/"
run "./deploy.sh"
run "ssh -F lab/ssh_config vps 'cd /opt/bozor && docker compose exec -T db psql -q -v ON_ERROR_STOP=1' < seed.sql"
run "ssh -F lab/ssh_config vps docker exec bozor-caddy-1 cat /data/caddy/pki/authorities/local/root.crt > lab/caddy-root.crt"
run "cat lab/curlrc"
run "curl -K lab/curlrc https://bozor.test/health"

# 1. Bitta soʻrov: login, keyin buyurtma
run "curl -K lab/curlrc -c lab/cookie.txt --json '{\"email\":\"dilnoza@bozor.test\",\"password\":\"tarvuz-osmon-qalam-ariq-27\"}' https://bozor.test/login"
srv "docker compose exec db psql -c \"ALTER SYSTEM SET log_statement = 'all'\" -c 'SELECT pg_reload_conf()'"
run "curl -v -K lab/curlrc -b lab/cookie.txt --json '{\"items\":[{\"product_id\":1,\"quantity\":2}]}' https://bozor.test/orders"
sleep 2
srv "docker compose exec db psql -c 'ALTER SYSTEM RESET log_statement' -c 'SELECT pg_reload_conf()'"

# 2. Har bosqichning izi serverda
srv "docker compose logs --no-log-prefix caddy | grep /orders | jq '{ip: .request.client_ip, uri: .request.uri, status, duration, id: .resp_headers.\"X-Request-Id\"[0]}'"
ID=$(ssh -F lab/ssh_config vps "cd /opt/bozor && docker compose logs --no-log-prefix caddy" 2>/dev/null | grep /orders | tail -1 | jq -r '.resp_headers["X-Request-Id"][0]')
srv "docker compose logs --no-log-prefix api | grep $ID"
srv "docker compose logs --no-log-prefix db | grep -E 'begin|INSERT|UPDATE|commit'"
srv "docker compose exec db psql -c 'SELECT id, user_id, status FROM orders WHERE id = 43' -c 'SELECT id, name, stock FROM products WHERE id = 1'"

# 3. Tuzatish (commit B): realIP + TRUSTED_PROXY; release (commit C) + teg
cp "$T/main.go" cmd/api/main.go; cp "$T/compose.yaml" deploy/compose.yaml
git add -A && commit '2026-11-30T10:00:00+05:00' "Caddy ortida mijoz IP'si (TRUSTED_PROXY)"
mv "$T/CHANGELOG.md" CHANGELOG.md
git add -A && commit '2026-11-30T10:30:00+05:00' "release: v1.0.0"
run "git diff HEAD~2 --stat"
run "GIT_COMMITTER_DATE='2026-11-30T10:31:00+05:00' git tag -a v1.0.0 -m 'bozor v1'"
run "git describe --tags --always"
run "git log --oneline --decorate -3"
run "scp -F lab/ssh_config deploy/compose.yaml vps:/opt/bozor/"
run "./deploy.sh"
run "curl -K lab/curlrc https://bozor.test/health"

# 4. Tuzatishning izi: mijoz IP'si, soxta X-Forwarded-For
run "curl -K lab/curlrc -s -o /dev/null -H 'X-Forwarded-For: 6.6.6.6' https://bozor.test/health"
srv "docker compose logs --no-log-prefix api | tail -1"
srv "docker compose logs --no-log-prefix api | grep '\"config\"'"

# 5. Retro: dalillar
run "curl -K lab/curlrc -b lab/cookie.txt --json '{\"items\":[{\"product_id\":4,\"quantity\":3}]}' https://bozor.test/orders"
srv "docker compose exec db psql -At -c 'SELECT left(password_hash, 31) FROM users LIMIT 1'"
srv "docker compose exec db psql -At -c 'SELECT length(token_hash) FROM sessions LIMIT 1'"

# 6. Vazifa: smoke
run "go run ./cmd/smoke -resolve 203.0.113.10 -cacert lab/caddy-root.crt -version v1.0.0"
run "go run ./cmd/smoke -resolve 203.0.113.10 -cacert lab/caddy-root.crt -version v1.0.1"

# 7. Oraliq savol: tegdan keyin yana bitta commit
git commit -q --allow-empty -m "README: laboratoriya"
run "git describe --tags --always"

# 8. Tozalash
run "./lab/vps.sh down"
for t in $(git log --format=%h); do docker rmi "bozor:$t" >/dev/null 2>&1; done
rm -rf "$T"
echo "# tugadi"
