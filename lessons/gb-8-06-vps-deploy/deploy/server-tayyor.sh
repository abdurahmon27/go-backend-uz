#!/bin/sh
# server-tayyor.sh — yangi serverda BIR MARTA, root sifatida (GB-8.06):
#   ssh -F lab/ssh_config root@vps sh < deploy/server-tayyor.sh
# Docker oldindan oʻrnatilgan boʻlsin (docs.docker.com/engine/install/debian). Laboratoriya VPS'ida u bor.
set -eu
# Qayta ishga tushirilsa, useradd «user already exists» bilan toʻxtaydi (set -e): .env'dagi parollar qayta yaratilmaydi.
# deploy — deploy qiladigan oddiy foydalanuvchi. docker guruhi: Docker'ni sudo'siz boshqaradi.
# Diqqat: docker guruhi amalda root huquqi (istalgan papkani konteynerga ulab oʻzgartira oladi) — bu kalitni asrang.
useradd -m -s /bin/bash -G docker deploy
install -d -m 700 -o deploy -g deploy /home/deploy/.ssh
install -m 600 -o deploy -g deploy /root/.ssh/authorized_keys /home/deploy/.ssh/
# SSH: root bilan kirish va password usuli oʻchiq. Lab Debian sozlamasida KbdInteractiveAuthentication ham no.
# Boshqa serverda samarali sozlamani sshd -T bilan tekshiring: bu ikki qator barcha usullarni cheklamaydi.
printf 'PermitRootLogin no\nPasswordAuthentication no\n' > /etc/ssh/sshd_config.d/bozor.conf
# sshd -t: sozlama xato boʻlsa reload qilinmaydi (aks holda serverga kirolmay qolish mumkin).
# Haqiqiy serverda: root sessiyasini yopmasdan, ikkinchi terminalda «ssh … deploy@…» ishlashini tekshiring.
sshd -t
systemctl reload ssh
# /opt/bozor — serverdagi bozor papkasi. .env: parollar shu yerda yaratiladi, serverdan chiqmaydi.
install -d -o deploy -g deploy /opt/bozor
umask 077
printf 'POSTGRES_PASSWORD=%s\nAPP_PASSWORD=%s\nTAG=\n' "$(openssl rand -hex 16)" "$(openssl rand -hex 16)" > /opt/bozor/.env
chown deploy:deploy /opt/bozor/.env
