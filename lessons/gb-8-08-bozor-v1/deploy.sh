#!/bin/bash
# deploy.sh — noutbukda (GB-8.06): image qurish → serverga yuborish → serverda yangilash.sh.
# Versiya — hozirgi git commit'i. Serverga SSH: lab/ssh_config (haqiqiy serverda bu blok ~/.ssh/config'da turadi).
set -euo pipefail
# Commit qilinmagan oʻzgarish boʻlsa, image teg (commit) bilan mos kelmaydi: deploy qilinmaydi.
status=$(git status --porcelain --untracked-files=all)
[ -z "$status" ] || { echo "commit qilinmagan oʻzgarish bor" >&2; exit 1; }
tag=$(git rev-parse --short HEAD)
# GB-8.08: versiya — git describe: commit'da teg boʻlsa uning nomi (v1.0.0), boʻlmasa «v1.0.0-2-g<sha>» yoki SHA.
# Image tegi esa doim SHA: yangilash.sh faqat shuni qabul qiladi.
version=$(git describe --tags --always)
docker build -q --build-arg VERSION="$version" -t "bozor:$tag" .
docker save "bozor:$tag" | ssh -F lab/ssh_config vps docker load
ssh -F lab/ssh_config vps /opt/bozor/yangilash.sh "$tag"
