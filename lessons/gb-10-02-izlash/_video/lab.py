"""GB-10.02: actual API + Postgres + separate relay process; only this compose project.
sekin: one pathological WHERE in a temporary snapshot. tuzat: unchanged typed WHERE.
xato: omit worker extraction in temp snapshot, showing a real broken trace assertion.
Raw Jaeger API payloads and process logs remain in _video/evidence; binaries cleaned up.
"""
import base64, hashlib, json, os, shutil, signal, socket, subprocess, sys, tempfile, time, urllib.request
from pathlib import Path
ROOT = Path(__file__).resolve().parents[1]
E = ROOT / '_video/evidence'; E.mkdir(exist_ok=True)
ENV = dict(os.environ, CGO_ENABLED='0', GOTOOLCHAIN='go1.27.4',
 DATABASE_URL='postgres://bozor:bozor-lab@127.0.0.1:15775/bozor?sslmode=disable',
 OTEL_EXPORTER_OTLP_ENDPOINT='http://127.0.0.1:14385', BOZOR_TRACE_RATIO='1',
 BOZOR_METRICS_ADDR='127.0.0.1:19076', HOST='127.0.0.1', PORT='18775',
 YETKAZISH_WEBHOOK_SECRET='whsec_'+base64.b64encode(b'gb1002-local-only-secret-32bytes!').decode())

def run(args, cwd=ROOT, **kw):
 return subprocess.run(args, cwd=cwd, env=ENV, check=True, **kw)

def sql(s):
 p=run(['docker','compose','exec','-T','db','psql','-XAt','-v','ON_ERROR_STOP=1'], input=s, text=True, capture_output=True)
 return p.stdout.strip()

def free_port(port):
 with socket.socket() as s:
  s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1); s.bind(('127.0.0.1',port))

def ready(port,proc):
 for _ in range(200):
  if proc.poll() is not None: raise RuntimeError(f'jarayon tugadi: {proc.args}')
  try:
   with socket.create_connection(('127.0.0.1',port),.1): return
  except OSError: time.sleep(.05)
 raise RuntimeError('port ochilmadi')

def experiment(mode):
 for port in (18775,19076,18875): free_port(port)
 with tempfile.TemporaryDirectory(prefix='gb-10-02-lab-') as tmp:
  tmp=Path(tmp); src=tmp/'bozor'
  shutil.copytree(ROOT,src,ignore=shutil.ignore_patterns('solution','evidence','__pycache__'))
  if mode=='sekin':
   p=src/'internal/store/orders.go'
   s=p.read_text(); old='UPDATE orders SET note = $3 WHERE id = $1 AND user_id = $2'
   assert s.count(old)==1
   p.write_text(s.replace(old,'UPDATE orders SET note = $3 WHERE id::text = $1::bigint::text AND user_id = $2'))
  if mode=='xato':
   p=src/'internal/outbox/outbox.go';s=p.read_text()
   old='ctx = tracing.WorkerContext(ctx, e.Traceparent, e.Tracestate)';assert old in s
   p.write_text(s.replace(old,'// sinov: Extract unutilgan'))
  log=(E/f'{mode}-build.txt').open('w')
  for name in ('api','relay','yetkazish'):
   run(['go','build','-o',str(tmp/name),'./cmd/'+name],cwd=src,stdout=log,stderr=log)
  # Only this project's database. Goose has CGO disabled when installed; executable already present.
  run([(shutil.which('goose') or str(Path.home()/'go/bin/goose')),'-dir',str(ROOT/'migrations'),'postgres',ENV['DATABASE_URL'],'up'],stdout=log,stderr=log)
  sql('DROP TABLE IF EXISTS deliveries, processed_events;')
  sql((ROOT/'seed.sql').read_text())
  sql("INSERT INTO orders(user_id) SELECT 1 FROM generate_series(1,600000); ANALYZE orders;")
  token='gb1002-lab-session'
  sql("INSERT INTO sessions(token_hash,user_id,expires_at) VALUES (decode('"+hashlib.sha256(token.encode()).hexdigest()+"','hex'),1,now()+interval '1 hour');")
  # Keep EXPLAIN evidence separate from trace timing; no artificial sleep.
  pred='id::text = \'41\'::text' if mode=='sekin' else 'id = 41'
  (E/f'{mode}-plan.txt').write_text(sql('EXPLAIN (ANALYZE, BUFFERS) UPDATE orders SET note=\'sinov\' WHERE '+pred+' AND user_id=1;'))
  procs=[];logs=[]
  try:
   for name,args,port in [('api',[],18775),('yetkazish',['-addr','127.0.0.1:18875'],18875)]:
    f=(E/f'{mode}-{name}.txt').open('w'); logs.append(f)
    p=subprocess.Popen([str(tmp/name),*args],env=ENV,cwd=ROOT,stdout=f,stderr=f);procs.append(p);ready(port,p)
   # No incoming parent. API generates the root's ID; read actual bytes back from outbox.
   req=urllib.request.Request('http://127.0.0.1:18775/orders/41', data=b'{"note":"Chilonzor, sinov manzili"}', method='PATCH', headers={'Content-Type':'application/json','Cookie':'__Host-session='+token})
   with urllib.request.urlopen(req,timeout=10) as r: status=r.status;r.read()
   header=sql('SELECT traceparent FROM outbox ORDER BY id DESC LIMIT 1;')
   (E/f'{mode}-header.txt').write_text(header+'\n')
   # Request is FINISHED before the separate relay starts. Context crosses persisted SQL bytes.
   f=(E/f'{mode}-relay.txt').open('w');logs.append(f)
   p=subprocess.Popen([str(tmp/'relay'),'-url','http://127.0.0.1:18875/events','-har','50ms','-batch','1'],env=ENV,cwd=ROOT,stdout=f,stderr=f);procs.append(p)
   for _ in range(200):
    if sql('SELECT count(*) FROM outbox WHERE sent_at IS NOT NULL;')=='1': break
    if p.poll() is not None: raise RuntimeError('relay tugadi')
    time.sleep(.05)
   else: raise RuntimeError('event yuborilmadi')
  finally:
   for p in reversed(procs):
    if p.poll() is None: p.send_signal(signal.SIGTERM)
    try:p.wait(timeout=10)
    except subprocess.TimeoutExpired:p.kill();p.wait();raise
   for f in logs:f.close()
  log.close()
  traceid=header.split('-')[1]
  for _ in range(100):
   try:
    with urllib.request.urlopen('http://127.0.0.1:16695/api/traces/'+traceid,timeout=3) as r:data=json.load(r)
    spans=data['data'][0]['spans']
    if any(s['operationName']=='outbox.deliver' for s in spans) or mode=='xato':break
   except Exception:pass
   time.sleep(.1)
  (E/f'{mode}-jaeger.json').write_text(json.dumps(data,indent=2))
  trace=data['data'][0]; spans=trace['spans']; root=next(s for s in spans if s['operationName']=='PATCH /orders/{id}')
  worker=next((s for s in spans if s['operationName']=='outbox.deliver'),None)
  query=max((s for s in spans if s['operationName']=='postgres.UPDATE'),key=lambda s:s['duration'])
  lines=[f'HTTP {status}',f"postgres.UPDATE {query['duration']/1000:.3f} ms",f"PATCH /orders/{{id}} {root['duration']/1000:.3f} ms",'worker shu trace: '+('ha' if worker else 'yoʻq')]
  if worker:
   assert any(r['spanID']==root['spanID'] for r in worker['references']), 'parent span mos emas'
   assert trace['processes'][worker['processID']]['serviceName']=='bozor-relay'
   lines.append(f"outbox.deliver {worker['duration']/1000:.3f} ms")
  if mode=='xato':
   assert worker is None
   lines.append('XATO: worker API trace ichida topilmadi')
  print('\n'.join(lines));(E/f'{mode}.txt').write_text('\n'.join(lines)+'\n')

mode=sys.argv[1] if len(sys.argv)>1 else ''
if mode in ('sekin','tuzat','xato'):experiment(mode)
elif mode=='izlar':
 header=(E/'sekin-header.txt').read_text().strip(); traceid=header.split('-')[1]
 url='http://127.0.0.1:16695/api/traces/'+traceid
 with urllib.request.urlopen(url,timeout=5) as r: payload=json.load(r)
 (E/'izlar-jaeger.json').write_text(json.dumps(payload,indent=2))
 spans=sorted(payload['data'][0]['spans'],key=lambda s:s['startTime'])
 selected=[s for s in spans if s['operationName'] in ('PATCH /orders/{id}','postgres.UPDATE','outbox.deliver')]
 lines=[url]+[s['operationName']+' '+format(s['duration']/1000,'.3f')+' ms' for s in selected]
 print('\n'.join(lines));(E/'izlar.txt').write_text('\n'.join(lines)+'\n')
 # Same startTime axis, 5ms per character. Bars are a reduced view of real API spans, not invented latency.
 root=next(s for s in spans if s['operationName']=='PATCH /orders/{id}')
 main=[root, max((s for s in spans if s['operationName']=='postgres.UPDATE'),key=lambda s:s['duration']),next(s for s in spans if s['operationName']=='outbox.deliver')]
 bars=[]
 for name,span in zip(('HTTP','SQL','worker'),main):
  offset=round((span['startTime']-root['startTime'])/5000)
  width=max(1,round(span['duration']/5000))
  bars.append(name.ljust(7)+' '*offset+'├'+'─'*width+'┤')
 (E/'waterfall.txt').write_text('\n'.join(bars)+'\n')
elif mode=='header': print((E/'tuzat-header.txt').read_text(),end='')
elif mode=='test':
 p=subprocess.run(['go','test','./...'],env=ENV,cwd=ROOT,capture_output=True,text=True)
 print(p.stdout+p.stderr,end='');sys.exit(p.returncode)
else: raise SystemExit('lab.sh sekin | izlar | tuzat | xato | header | test')
