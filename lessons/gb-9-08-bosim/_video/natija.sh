#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
# Faqat yozilgan real oʻlchovni oʻqiydi; yangisi: ./_video/olchash.sh USUL.
python3 - "$1" <<'PY'
import json,sys
r=json.load(open('_video/'+sys.argv[1]+'.json'))[-1]
print('qabul=%d rad=%d' % (r['accepted'],r['rejected']))
print('p99=%.0fms' % r['p99_ms'])
print('goroutine=%d' % r['goroutine_peak'])
print('RSS=%.0fMiB' % r['rss_mib_peak'])
PY
