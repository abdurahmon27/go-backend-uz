#!/bin/sh
# yangilash.sh <tag> — serverda (GB-8.06): migratsiya → almashtirish → health check → kerak boʻlsa rollback.
# deploy.sh uni SSH orqali chaqiradi. .env'dagi TAG — hozir ishlayotgan versiya; u faqat muvaffaqiyatdan keyin yangilanadi.
set -eu
cd /opt/bozor
case $1 in *[!0-9a-f]* | '') echo "teg notoʻgʻri: $1" >&2; exit 2 ;; esac # faqat commit SHA (sed'ga ham xavfsiz)
TAG=$1 docker compose run --rm migrate
if TAG=$1 docker compose up -d --wait --wait-timeout 30 api caddy; then
	sed -i "s/^TAG=.*/TAG=$1/" .env
	echo "deploy: $1 ishlayapti"
else
	echo "deploy: $1 sogʻlom emas, rollback"
	docker compose logs --tail 1 api
	docker compose up -d --wait api
	exit 1
fi
