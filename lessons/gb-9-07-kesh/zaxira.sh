#!/bin/sh
# zaxira.sh — bozor bazasining zaxira nusxasi (GB-8.07). Shu papkadan ishga tushiriladi: ./zaxira.sh
# Jadval boʻyicha: deploy/bozor-zaxira.timer (har kecha 03:00). Tiklash: README, «Tiklash mashqi».
#   zaxira/<sana_soat>-bozor.dump   pg_dump -Fc: bitta baza (jadvallar, maʼlumot, indekslar), siqilgan
#   zaxira/<sana_soat>-roles.sql    pg_dumpall --roles-only: rollar va parol xeshlari (pg_dump ularni olmaydi)
# Ikkala faylda ham maxfiy maʼlumot bor (parol xeshlari, foydalanuvchilar): ruxsatlar faqat egasiga (umask 077).
# Bir vaqtda ikki nusxa ishlamasin: systemd bitta unit'ni parallel ishga tushirmaydi; qoʻlda ham
# systemctl start bozor-zaxira.service bilan ishga tushiring (README).
set -eu
umask 077
vaqt=$(date +%F_%H%M)
mkdir -p zaxira
docker compose exec -T db pg_dump -Fc bozor > zaxira/bozor.tmp
docker compose exec -T db pg_dumpall --roles-only > zaxira/roles.tmp
grep -q '^CREATE ROLE' zaxira/roles.tmp # rollar fayli boʻsh emas: kamida bitta rol bor
docker compose exec -T db pg_restore -f /dev/null < zaxira/bozor.tmp # arxivni oxirigacha oʻqiydi: buzilgan boʻlsa — xato
mv zaxira/roles.tmp "zaxira/$vaqt-roles.sql"
mv zaxira/bozor.tmp "zaxira/$vaqt-bozor.dump"
find zaxira -type f -mtime +14 -delete # faqat yuqoridagilar muvaffaqiyatli boʻlsa (set -e)
