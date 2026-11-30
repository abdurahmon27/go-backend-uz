#!/bin/sh
# lab/vps.sh — laboratoriya VPS'i (GB-8.06). Haqiqiy server EMAS: shu kompyuterdagi Debian konteyneri
# (systemd, sshd, Docker), IP 203.0.113.10 — hujjatlar uchun ajratilgan manzil (RFC 5737), internetda yoʻq.
#   ./lab/vps.sh        — yaratish (avval: ssh-keygen -t ed25519 -f lab/deploy_key -N '')
#   ./lab/vps.sh down   — hammasini oʻchirish: konteyner, uning ikki volume'i (Docker va containerd), tarmoq
# Konteyner --privileged: ichidagi systemd va Docker'ga kerak. Faqat laboratoriya uchun.
set -eu
cd "$(dirname "$0")/.."
case "${1:-up}" in
up)
	if [ ! -f lab/deploy_key.pub ]; then
		echo "lab/deploy_key.pub yoʻq: avval ssh-keygen -t ed25519 -f lab/deploy_key -N ''" >&2
		exit 1
	fi
	# Provayder server yaratganda sizning ochiq kalitingizni root'ning authorized_keys'iga qoʻyadi: bu yerda ham.
	docker build -q -t gb808-vps:lab --build-arg ROOT_KEY="$(cat lab/deploy_key.pub)" lab/vps >/dev/null
	docker network inspect gb808-vps-net >/dev/null 2>&1 ||
		docker network create --subnet 203.0.113.0/24 gb808-vps-net >/dev/null
	docker run -d --name gb808-vps --hostname bozor-vps --privileged --cgroupns=private \
		--network gb808-vps-net --ip 203.0.113.10 --tmpfs /run --tmpfs /run/lock \
		-v gb808-vps-docker:/var/lib/docker -v gb808-vps-containerd:/var/lib/containerd gb808-vps:lab >/dev/null
	until docker exec gb808-vps docker info >/dev/null 2>&1; do sleep 1; done
	# Trafikni tejash: kerakli image'lar shu kompyuterdan yuklanadi (haqiqiy VPS'da compose ularni Docker Hub'dan oladi).
	for img in postgres:18-alpine caddy:2; do
		docker image inspect "$img" >/dev/null 2>&1 || docker pull -q "$img" >/dev/null
		docker save "$img" | docker exec -i gb808-vps docker load -q >/dev/null
	done
	echo "VPS tayyor: 203.0.113.10 (bozor-vps)"
	;;
down)
	docker rm -f gb808-vps >/dev/null 2>&1 || true
	docker volume rm gb808-vps-docker gb808-vps-containerd >/dev/null 2>&1 || true
	docker network rm gb808-vps-net >/dev/null 2>&1 || true
	rm -f lab/known_hosts
	echo "VPS oʻchirildi"
	;;
*)
	echo "ishlatish: ./lab/vps.sh [up|down]" >&2
	exit 2
	;;
esac
