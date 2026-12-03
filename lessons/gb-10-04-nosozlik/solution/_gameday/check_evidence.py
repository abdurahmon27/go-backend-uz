"""Audit saved measurement provenance without injecting any fault."""
import json
from pathlib import Path
E=Path(__file__).resolve().parents[1]/'natija/gameday'
phases=('normal','latency','timeout','retry','live-recovery','recovery')
for phase in phases:
 r=json.loads((E/(phase+'.json')).read_text())
 stats=json.loads((E/(phase+'-stats.json')).read_text())
 logs=[json.loads(x) for x in (E/(phase+'-measured-logs.jsonl')).read_text().splitlines()]
 assert r['scheduled']==r['completed']==len(r['samples'])==400
 assert r['success']+r['rejected_503']+r['errors']+r['other_status']==400
 assert len(logs)==stats['admitted']==r['success']+r['other_status']
 assert sum(x['status']==200 for x in logs)==r['success']
 if r['success']==0:
  assert not (E/(phase+'-waterfall.json')).exists(), 'zero-success phase cannot export a success trace'
  continue
 w=json.loads((E/(phase+'-waterfall.json')).read_text())
 assert w['trace_id'] in {x['trace_id'] for x in logs if x['status']==200}
 raw=json.loads((E/(phase+'-traces.json')).read_text())['data'][0]
 assert raw['traceID']==w['trace_id']
 root=next(x for x in raw['spans'] if x['operationName']=='GET /products')
 db=next(x for x in raw['spans'] if x['operationName']=='postgres.SELECT')
 assert any(ref.get('spanID')==root['spanID'] for ref in db['references'])
 assert root['duration']/1000==w['http_ms'] and db['duration']/1000==w['db_ms']
 assert w['trace_id'] in (E/(phase+'-waterfall.txt')).read_text()
 assert (E/(phase+'-log.txt')).read_text().count(w['trace_id'])==2
retry=json.loads((E/'retry-stats.json').read_text())
assert retry['attempts']-retry['admitted']==16
for phase in ['normal','live-recovery','recovery']:
 r=json.loads((E/(phase+'.json')).read_text())
 assert r['success']==400 and r['all']['p99_ms']<=10 and r['lag']['max_ms']<=100
print('Dalil auditi: 6 faza, barcha 400 namuna, phase log/trace IDlari va tiklanish mezonlari mos')
