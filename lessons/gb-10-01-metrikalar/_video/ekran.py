import json
from pathlib import Path
import re
import sys
p=Path(__file__).resolve().parent/'evidence'
raw=(p/'hist-yaxshi-metrics.txt').read_text().splitlines()
def pick(prefix):return [x for x in raw if x.startswith(prefix)]
section=sys.argv[1]
if section=='counter':lines=pick('# HELP bozor_http_requests_total')+pick('# TYPE bozor_http_requests_total')+[x for x in pick('bozor_http_requests_total{') if 'GET /delay' in x]
elif section=='hist-type':lines=pick('# HELP bozor_http_request_duration_seconds')+pick('# TYPE bozor_http_request_duration_seconds')
elif section=='buckets':lines=[x for x in pick('bozor_http_request_duration_seconds_bucket{') if 'GET /delay' in x and any(f'le="{v}"' in x for v in ('0.025','0.085','+Inf'))]
elif section=='sum-count':lines=[x for x in raw if x.startswith(('bozor_http_request_duration_seconds_sum{','bozor_http_request_duration_seconds_count{')) and 'GET /delay' in x]
elif section=='errors':lines=[x for x in raw if x.startswith('bozor_http_errors_total{')]+[x for x in pick('bozor_http_requests_total{') if 'status="503"' in x]
elif section=='histogram':
 lines=['usul             p50(ms)   p99(ms)']
 for mode in ('yomon','yaxshi'):
  d=json.loads((p/f'hist-{mode}.json').read_text())
  lines += [f'{mode}: client   {d["client_p50_ms"]:7.2f}   {d["client_p99_ms"]:7.2f}',f'{mode}: baho     {d["p50_ms"]:7.2f}   {d["p99_ms"]:7.2f}']
elif section=='cardinality':
 lines=['usul       series     RSS: oldin → keyin (MiB)']
 for mode in ('xom','yaxshi'):
  d=json.loads((p/f'card-{mode}.json').read_text())
  lines.append(f'{mode:8} {d["series"]:8.0f}     {d["rss_before_mib"]:.1f} → {d["rss_after_mib"]:.1f}')
elif section=='benchmark':
 text=(p/'benchstat.txt').read_text()
 # Extract benchstat medians and intervals; no invented precision.
 vals=re.findall(r'Request/(plain|metrics)\s+([\d.]+)([nµum]?)\s+±\s*([\d]+)%',text)
 lines=['usul      ns/op (ishonch)   B/op  allocs/op']
 timings=[]
 for index,(name,value,unit,interval) in enumerate(vals[:2]):
  ns=float(value)*{"n":1,"µ":1000,"u":1000,"m":1000000,"":1000000000}[unit]
  timings.append(ns)
  memory=float(vals[2+index][1]);allocations=float(vals[4+index][1])
  lines.append(f'{name:8} {ns:6.2f} (±{interval}%)   {memory:g}     {allocations:g}')
 lines.append(f'farq: {timings[1]-timings[0]:.2f} ns/soʻrov')
elif section=='task':
 text=(p/'starter.txt').read_text()
 # The diagnostic prefix and example path are intentionally hidden for width.
 line=next(x for x in text.splitlines() if 'topilmagan yoʻllar route=unmatched boʻlishi kerak' in x)
 lines=['FAIL: TestUnmatchedRouteTask','… '+line.split(': ',1)[1].split(';',1)[0]]
else:raise SystemExit('nomaʼlum bo‘lim')
print('\n'.join(lines))
