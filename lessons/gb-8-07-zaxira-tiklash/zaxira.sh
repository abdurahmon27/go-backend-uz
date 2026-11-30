#!/bin/sh
# zaxira.sh — bozor bazasining zaxira nusxasi (GB-8.07). Shu papkadan ishga tushiriladi: ./zaxira.sh
# Jadval boʻyicha: deploy/bozor-zaxira.timer (har kecha 03:00). Tiklash: README, «Tiklash mashqi».
#   zaxira/<sana_soat>-<noyob>-bozor.dump   pg_dump -Fc: bitta baza, siqilgan
#   zaxira/<sana_soat>-<noyob>-roles.sql    pg_dumpall --roles-only: rollar va parol xeshlari
# Ikkala faylda maxfiy maʼlumot bor: yangi fayllar faqat egasiga oʻqish-yozish (umask 077).
# mktemp har ishga alohida papka yaratadi; fayllar tayyor boʻlgach uning yoniga koʻchadi.
# Qoʻlda ham systemctl start bozor-zaxira.service bilan ishga tushirish mumkin (README).
set -eu
umask 077
mkdir -p zaxira
vaqt=$(mktemp -d "zaxira/$(date +%F_%H%M)-XXXXXX")
docker compose exec -T db pg_dump -Fc bozor > "$vaqt/bozor.tmp"
docker compose exec -T db pg_dumpall --roles-only > "$vaqt/roles.tmp"
grep -q '^CREATE ROLE' "$vaqt/roles.tmp" # kamida bitta rol bor
docker compose exec -T db pg_restore -f /dev/null < "$vaqt/bozor.tmp" # tuzilishni tekshiradi, mazmunni emas
mv "$vaqt/roles.tmp" "$vaqt-roles.sql"
mv "$vaqt/bozor.tmp" "$vaqt-bozor.dump"
rmdir "$vaqt"
find zaxira -type f -mtime +13 -delete # kamida 14 sutka; faqat yuqoridagilar muvaffaqiyatli boʻlsa
