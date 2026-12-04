"""Bounded local gb1005 experiment; retain raw evidence and clean only owned resources."""
import csv,json,os,signal,socket,subprocess,sys,tempfile,time,urllib.request,urllib.error
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]; E=ROOT/'natija/gameday';E.mkdir(parents=True,exist_ok=True)
ENV=dict(os.environ,GOTOOLCHAIN='go1.27.4',CGO_ENABLED='0',GOMAXPROCS='1',DATABASE_URL='postgres://bozor:bozor-lab@127.0.0.1:15955/bozor?sslmode=disable',OTEL_EXPORTER_OTLP_ENDPOINT='http://127.0.0.1:14553')
API='http://127.0.0.1:18574'; PHASES=('normal','latency','timeout','retry','live-recovery','recovery')
def run(args,**kw):return subprocess.run(args,cwd=ROOT,env=ENV,check=True,**kw)
def http(url,data=None,method=None):
 req=urllib.request.Request(url,data=None if data is None else json.dumps(data).encode(),method=method,headers={'Content-Type':'application/json'})
 with urllib.request.urlopen(req,timeout=3) as r:
  b=r.read();return json.loads(b) if b else None
def clear():
 for t in http(API+'/proxies/pg')['toxics']:http(API+'/proxies/pg/toxics/'+t['name'],method='DELETE')
def ready(proc):
 for _ in range(300):
  if proc.poll() is not None:raise RuntimeError('adapter tugadi: logni oʻqing')
  try:http('http://127.0.0.1:19142/stats');return
  except OSError:time.sleep(.05)
 raise RuntimeError('adapter tayyor boʻlmadi')
def textget(url):
 with urllib.request.urlopen(url,timeout=3) as r:return r.read().decode()
def traces(phase):
 source='retry' if phase=='live-recovery' else phase
 logs=[json.loads(s) for s in (E/(source+'-server.jsonl')).read_text().splitlines()]
 logs=[s for s in logs if s.get('msg')=='katalog']
 offset=40
 if phase=='live-recovery':offset+=json.loads((E/'retry-stats.json').read_text())['admitted']+40
 count=json.loads((E/(phase+'-stats.json')).read_text())['admitted']
 window=logs[offset:offset+count]
 assert len(window)==count, 'phase log window is incomplete'
 (E/(phase+'-measured-logs.jsonl')).write_text(''.join(json.dumps(s,ensure_ascii=False)+'\n' for s in window))
 success=[s for s in window if s.get('status')==200]
 if not success:return
 log=max(success,key=lambda s:s['dur_ms']);tid=log['trace_id']
 data=http('http://127.0.0.1:16853/api/traces/'+tid)
 (E/(phase+'-traces.json')).write_text(json.dumps(data,indent=2))
 tr=data['data'][0];root=next(s for s in tr['spans'] if s['operationName']=='GET /products')
 db=max((s for s in tr['spans'] if s['operationName']=='postgres.SELECT' and any(ref.get('spanID')==root['spanID'] for ref in s['references'])),key=lambda s:s['duration'])
 obj={'trace_id':tid,'http_ms':root['duration']/1000,'db_ms':db['duration']/1000,'db_start_ms':(db['startTime']-root['startTime'])/1000,'log':log}
 (E/(phase+'-waterfall.json')).write_text(json.dumps(obj,indent=2));(E/(phase+'-waterfall.txt')).write_text(f"trace_id {tid}\nGET /products {obj['http_ms']:.3f} ms\npostgres.SELECT {obj['db_ms']:.3f} ms\n")
 (E/(phase+'-log.txt')).write_text('waterfall trace_id='+tid+'\n'+json.dumps({k:log[k] for k in ('trace_id','status','dur_ms','err')},ensure_ascii=False)+'\n')
def measure(phase,bins):
 clear()
 with (E/(phase+'-server.jsonl')).open('w') as log:
  proc=subprocess.Popen(['taskset','-c','8',str(bins/'gameday')]+(['-retry'] if phase=='retry' else []),cwd=ROOT,env=ENV,stdout=log,stderr=log)
  try:
   ready(proc);run(['taskset','-c','9',str(bins/'yuktest'),'-url','http://127.0.0.1:18953/products','-duration','2s','-rate','20','-out',str(E/(phase+'-warm.json'))],capture_output=True,text=True,timeout=15)
   toxic=None
   if phase=='latency':toxic={'name':'sekin','type':'latency','stream':'downstream','toxicity':1,'attributes':{'latency':200,'jitter':20}}
   if phase in ('timeout','retry'):toxic={'name':'uzilish','type':'timeout','stream':'downstream','toxicity':1,'attributes':{'timeout':1500}}
   def perform(phase):
    before=http('http://127.0.0.1:19142/stats');(E/(phase+'-before-metrics.txt')).write_text(textget('http://127.0.0.1:19142/metrics'))
    if toxic:http(API+'/proxies/pg/toxics',toxic)
    (E/(phase+'-toxic.json')).write_text(json.dumps(http(API+'/proxies/pg'),indent=2));start=time.time()
    result=run(['taskset','-c','9',str(bins/'yuktest'),'-url','http://127.0.0.1:18953/products','-mode','open','-duration','5s','-rate','80','-out',str(E/(phase+'.json'))],capture_output=True,text=True,timeout=15)
    after=http('http://127.0.0.1:19142/stats');stats={k:after[k]-before[k] for k in before};stats.update(wall_seconds=time.time()-start,started_utc=time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(start)),load_after=Path('/proc/loadavg').read_text().strip())
    (E/(phase+'-stats.json')).write_text(json.dumps(stats,indent=2));(E/(phase+'.txt')).write_text(result.stdout);(E/(phase+'-metrics.txt')).write_text(textget('http://127.0.0.1:19142/metrics'))
    report=json.loads((E/(phase+'.json')).read_text())
    if report['lag']['max_ms']>100:raise RuntimeError('ABORT: generator lag >100 ms; run saqlandi')
    print(phase+': '+result.stdout.strip().replace('\n',' | '),flush=True)
   perform(phase)
   if phase=='retry':
    clear()
    run(['taskset','-c','9',str(bins/'yuktest'),'-url','http://127.0.0.1:18953/products','-duration','2s','-rate','20','-out',str(E/'live-recovery-warm.json')],capture_output=True,text=True,timeout=15)
    toxic=None
    perform('live-recovery')
  finally:
   clear()
   if proc.poll() is None:proc.send_signal(signal.SIGTERM)
   try:proc.wait(timeout=10)
   except subprocess.TimeoutExpired:proc.kill();proc.wait();raise
 for _ in range(30):
  time.sleep(.1)
  try:traces(phase)
  except (urllib.error.HTTPError,IndexError,StopIteration):continue
  if phase in ('timeout','retry') or (E/(phase+'-waterfall.json')).exists():break
 if phase=='retry':traces('live-recovery')
def summary():
 def metric(phase,before,key):
  path=E/(phase+('-before' if before else '')+'-metrics.txt')
  for line in path.read_text().splitlines():
   if line.startswith(key+' '):return float(line.rsplit(' ',1)[1])
  return 0
 def delta(phase,key):return int(metric(phase,False,key)-metric(phase,True,key))
 lines=[]
 for phase,le in [('normal','0.025'),('latency','0.1'),('latency','0.25')]:
  key='bozor_http_request_duration_seconds_bucket{route="GET /products",status="200",le="'+le+'"}'
  n=delta(phase,'bozor_http_requests_total{route="GET /products",status="200"}')
  lines.append(f'{phase} 200 le={le}s: {delta(phase,key)}/{n}')
 (E/'red.txt').write_text('\n'.join(lines)+'\n')
 rows=[]
 for p in PHASES:
  d=json.loads((E/(p+'.json')).read_text());s=json.loads((E/(p+'-stats.json')).read_text())
  rows.append(dict(phase=p,n=d['completed'],success=d['success'],rejected=d['rejected_503'],other=d['other_status'],errors=d['errors'],p99_ms=round(d['all']['p99_ms'],3),ok_p99_ms=round(d['ok']['p99_ms'],3),lag_max_ms=round(d['lag']['max_ms'],3),admitted=s['admitted'],attempts=s['attempts'],deadlines=s['deadlines']))
 with (E/'summary.csv').open('w') as f:w=csv.DictWriter(f,fieldnames=rows[0]);w.writeheader();w.writerows(rows)
 (E/'summary.json').write_text(json.dumps(rows,indent=2))
 for r in rows:print(f"{r['phase']}: success={r['success']} 503={r['rejected']} 504={r['other']} attempts={r['attempts']}")
 for p in ('normal','live-recovery','recovery'):
  r=next(r for r in rows if r['phase']==p)
  if not(r['success']==400 and r['rejected']==r['other']==r['errors']==0 and r['p99_ms']<=10 and r['lag_max_ms']<=100):raise RuntimeError(p+': REJA.md tiklanish sharti bajarilmadi')
mode=sys.argv[1] if len(sys.argv)>1 else 'help'
if mode=='reja':print((ROOT/'REJA.md').read_text())
elif mode=='run':
 for port in (15953,15955,18574,18953,19142,19253,16853,14553):
  with socket.socket() as s:s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('127.0.0.1',port))
 (E/'environment.json').write_text(json.dumps({'go':run(['go','version'],capture_output=True,text=True).stdout.strip(),'load_before':Path('/proc/loadavg').read_text().strip(),'render_queue':'fonda ishlaydi','affinity':'server CPU 8 / client CPU 9; GOMAXPROCS=1','machine':run(['uname','-a'],capture_output=True,text=True).stdout.strip()},indent=2))
 run(['docker','compose','--profile','metrics','up','-d','--wait','db','toxiproxy','jaeger','prometheus'])
 for _ in range(100):
  try:http(API+'/version');break
  except OSError:time.sleep(.1)
 else:raise RuntimeError('Toxiproxy tayyor emas')
 try:http(API+'/proxies',{'name':'pg','listen':'0.0.0.0:8666','upstream':'db:5432','enabled':True})
 except urllib.error.HTTPError as e:
  if e.code!=409:raise
 clear();(E/'toxiproxy-version.json').write_text(json.dumps(http(API+'/version')))
 with tempfile.TemporaryDirectory(prefix='gb-10-04-bins-') as tmp:
  bins=Path(tmp)
  for name in ('gameday','yuktest'):run(['go','build','-o',str(bins/name),'./cmd/'+name])
  try:
   for p in ('normal','latency','timeout','retry','recovery'):measure(p,bins)
   summary()
  finally:clear()
elif mode=='hisobot':summary()
elif mode=='xato':
 if json.loads((E/'latency.json').read_text())['rejected_503']:print('XATO: tez 503 bajarilgan ish emas\nTuzatish: success va xatoni ham tekshiring');sys.exit(1)
elif mode=='tozalash':run(['docker','compose','--profile','metrics','down','-v']);print('gb1005: konteyner va volumelar olib tashlandi')
else:print('gameday.sh reja | run | hisobot | xato | tozalash');sys.exit(2)
