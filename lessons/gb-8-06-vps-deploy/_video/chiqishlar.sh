#!/bin/sh
# _video/chiqishlar.sh — GB-8.06 videosidagi hamma buyruqni toza nusxada, ketma-ket ishga tushiradi va chiqishlarini
# chiqishlar.txt'ga yozadi. Laboratoriya VPS'i (lab/vps.sh) yaratiladi va oxirida oʻchiriladi.
# Talab: Docker, ssh/scp, git, curl. Ishlatish (ssh-keygen yozadigan «foydalanuvchi@kompyuter» izohi yashiriladi):
#   sh _video/chiqishlar.sh 2>&1 | sed "s/$(id -un)@$(hostname)/…/" > _video/chiqishlar.txt
set -u
L=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
W=$T/bozor
mkdir -p "$W"
rsync -a --exclude solution --exclude _video --exclude README.md --exclude TASK.md "$L/" "$W/"
cd "$W" || exit 1
export GIT_AUTHOR_NAME=bozor GIT_AUTHOR_EMAIL=bozor@bozor.test GIT_COMMITTER_NAME=bozor GIT_COMMITTER_EMAIL=bozor@bozor.test

run() { printf '\n$ %s\n' "$*"; sh -c "$*" 2>&1; echo "[kod $?]"; }
srv() { printf '\ndeploy@bozor-vps:/opt/bozor$ %s\n' "$*"; ssh -F lab/ssh_config vps "cd /opt/bozor && $*" 2>&1; echo "[kod $?]"; }
CURL="curl -sS --resolve bozor.test:443:203.0.113.10"

echo "# $(date -u +%FT%TZ) · $(go version 2>/dev/null) · docker $(docker version --format '{{.Server.Version}}') · $(ssh -V 2>&1) · $(curl --version | head -1 | cut -d' ' -f1-2)"
git init -q && git add -A && GIT_AUTHOR_DATE='2026-11-30T09:00:00+05:00' GIT_COMMITTER_DATE='2026-11-30T09:00:00+05:00' git commit -q -m "bozor: serverga tayyor"

# 1. SSH kalit va laboratoriya VPS'i
run "ssh-keygen -t ed25519 -f lab/deploy_key -N ''"
run "./lab/vps.sh"
run "ssh -F lab/ssh_config root@vps hostname"
run "ssh -F lab/ssh_config root@vps sh < deploy/server-tayyor.sh"
run "ssh -F lab/ssh_config vps id"
run "ssh -F lab/ssh_config root@vps hostname"
run "ssh -F lab/ssh_config vps hostname"
run "scp -F lab/ssh_config deploy/compose.yaml deploy/Caddyfile deploy/app-rol.sql deploy/yangilash.sh vps:/opt/bozor/"
srv "ls -lA"
srv "head -1 /etc/os-release; systemctl is-active ssh docker"

# 2. Birinchi deploy
run "git log --oneline -1"
TAG1=$(git rev-parse --short HEAD)
run "./deploy.sh"

# 3. HTTPS
run "curl --resolve bozor.test:443:203.0.113.10 https://bozor.test/health"
run "ssh -F lab/ssh_config vps docker exec bozor-caddy-1 cat /data/caddy/pki/authorities/local/root.crt > lab/caddy-root.crt"
run "head -1 lab/caddy-root.crt"
run "$CURL --cacert lab/caddy-root.crt https://bozor.test/health"
run "curl -sSI --resolve bozor.test:80:203.0.113.10 http://bozor.test/health"
run "$CURL --cacert lab/caddy-root.crt -I https://bozor.test/health"

# 4. Server ichida: rol va portlar
srv "docker compose ps --format 'table {{.Service}}\t{{.Image}}\t{{.Status}}'"
srv "docker compose exec db psql -U bozor_app -c 'DROP TABLE orders'"
srv "docker compose exec db psql -U bozor_app -c 'SELECT count(*) FROM products'"
srv "ss -tln"

# 5. Buzuq versiya: yangi sozlama serverdagi .env'da yoʻq
python3 - <<'PY'
p='cmd/api/config.go'; s=open(p).read()
old='''		errs = append(errs, errors.New("DATABASE_URL qoʻyilmagan: .env.example'ga qarang"))
	}
'''
s=s.replace(old, old+'''	if os.Getenv("SMS_TOKEN") == "" { // chek endi SMS bilan yuboriladi
		errs = append(errs, errors.New("SMS_TOKEN qoʻyilmagan"))
	}
''',1)
open(p,'w').write(s)
PY
GIT_AUTHOR_DATE='2026-11-30T10:00:00+05:00' GIT_COMMITTER_DATE='2026-11-30T10:00:00+05:00' git commit -qam "chek SMS bilan"
run "git log --oneline -2"
# Deploy paytida sayt: ikkinchi terminalda har soʻrovdan keyin 0,2 s kutish, status kodi lab/kodlar.txt'ga (README'dagi buyruq)
( while :; do $CURL --cacert lab/caddy-root.crt -o /dev/null -w '%{http_code}\n' --max-time 2 https://bozor.test/health 2>/dev/null; sleep 0.2; done ) > lab/kodlar.txt &
LOOP=$!
run "time ./deploy.sh"
sleep 1; kill $LOOP
run "$CURL --cacert lab/caddy-root.crt https://bozor.test/health"
run "uniq -c lab/kodlar.txt"
srv "grep TAG .env && ls -l .env"
# 6. Tozalash
run "./lab/vps.sh down"
docker rmi "bozor:$TAG1" "bozor:$(git rev-parse --short HEAD)" >/dev/null 2>&1
rm -rf "$T"
echo "# tugadi"
