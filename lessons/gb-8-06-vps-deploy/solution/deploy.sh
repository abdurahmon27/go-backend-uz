#!/bin/bash
# deploy.sh — noutbukda (GB-8.06): image qurish → serverga yuborish → serverda yangilash.sh.
# Versiya — hozirgi git commit'i. Serverga SSH: lab/ssh_config (haqiqiy serverda bu blok ~/.ssh/config'da turadi).
set -euo pipefail
# Commit qilinmagan oʻzgarish boʻlsa, image teg (commit) bilan mos kelmaydi: deploy qilinmaydi.
status=$(git status --porcelain --untracked-files=all)
[ -z "$status" ] || { echo "commit qilinmagan oʻzgarish bor" >&2; exit 1; }
tag=$(git rev-parse --short HEAD)
docker build -q --build-arg VERSION="$tag" -t "bozor:$tag" .
docker save "bozor:$tag" | ssh -F lab/ssh_config vps docker load
ssh -F lab/ssh_config vps /opt/bozor/yangilash.sh "$tag"
