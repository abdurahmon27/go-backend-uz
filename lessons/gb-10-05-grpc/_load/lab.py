#!/usr/bin/env python3
"""Reproducible local harness. All generated binaries live in a temporary directory."""
import datetime, json, os, pathlib, platform, subprocess, sys, tempfile, time, urllib.request
ROOT=pathlib.Path(__file__).resolve().parent.parent
OUT=ROOT/'natija'
ENV=dict(os.environ,CGO_ENABLED='0',GOTOOLCHAIN='go1.27.4',GOMAXPROCS='1')
SERVER_CORE=int(os.getenv('SERVER_CORE','8'))
CLIENT_CORE=int(os.getenv('CLIENT_CORE','9'))

def call(args,**kw):
 return subprocess.run(args,cwd=ROOT,env=ENV,check=True,**kw)

def http(url,method='GET'):
 with urllib.request.urlopen(urllib.request.Request(url,method=method),timeout=10) as r: return r.read()

def machine():
 return dict(captured_at=datetime.datetime.now(datetime.timezone.utc).isoformat(),go=call(['go','version'],capture_output=True,text=True).stdout.strip(),os=platform.platform(),
  cpu=next(x.split(':',1)[1].strip() for x in pathlib.Path('/proc/cpuinfo').read_text().splitlines() if x.startswith('model name')),
  server_cpu=SERVER_CORE,client_cpu=CLIENT_CORE,GOMAXPROCS=1,CGO_ENABLED=0,load_before=pathlib.Path('/proc/loadavg').read_text().strip(),
  warmup_seconds=2,duration_seconds=8,open_rate=400,closed_workers=4,stall_after_seconds=2,stall_seconds=1.5,
  background='Shared host: render queue and unrelated services may run; CPU affinity is not exclusive isolation.',
  topology=call(['lscpu','-e=CPU,CORE,SOCKET'],capture_output=True,text=True).stdout,
  kernel=platform.release(),affinity=sorted(os.sched_getaffinity(0)))

def one(tmp,name,mode,stall=False,shed=False):
 server=subprocess.Popen(['taskset','-c',str(SERVER_CORE),str(tmp/'yuklab')]+(['-shed'] if shed else []),
  cwd=ROOT,env=ENV,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
 try:
  url=server.stdout.readline().strip()
  if not url.startswith('http://127.0.0.1:'): raise RuntimeError('server failed: '+server.stderr.read())
  base=['taskset','-c',str(CLIENT_CORE),str(tmp/'yuk'),'-url',url+'/notification-preview','-mode',mode]
  call(base+['-duration','2s','-out',str(tmp/'warm.json')],capture_output=True,text=True)
  http(url+'/reset','POST')
  if stall: http(url+'/arm','POST')
  start=time.monotonic()
  result=call(base+['-duration','8s','-out',str(OUT/(name+'.json'))],capture_output=True,text=True)
  print(name,flush=True); print(result.stdout,end='',flush=True)
  (OUT/(name+'.txt')).write_text(result.stdout)
  r=json.loads((OUT/(name+'.json')).read_text())
  r['elapsed_seconds']=time.monotonic()-start
  r['load_after']=pathlib.Path('/proc/loadavg').read_text().strip()
  r['server_cpu']=SERVER_CORE;r['client_cpu']=CLIENT_CORE
  r['server_buckets']=json.loads(http(url+'/buckets'))
  (OUT/(name+'-metrics.txt')).write_bytes(http(url+'/metrics'))
  (OUT/(name+'.json')).write_text(json.dumps(r,indent=2)+'\n')
  return r
 finally:
  server.stdin.close()
  try: server.wait(timeout=12)
  except subprocess.TimeoutExpired: server.terminate();server.wait(timeout=5)
  if server.returncode: raise RuntimeError(server.stderr.read())

def p99_server(report):
 # Prometheus classic histogram_quantile uses cumulative bucket interpolation.
 # This is explicitly a local full-run equivalent, not a rolling rate() query.
 metrics=report['server_buckets']['histogram']
 hist=next(m['histogram'] for m in metrics if any(v['name']=='status' and v['value']=='204' for v in m['label']))
 total=hist['sample_count'];rank=.99*total;prev_count=0;prev_bound=0
 for b in hist['bucket']:
  bound=b['upper_bound'];count=b['cumulative_count']
  if count>=rank:
   return (prev_bound+(bound-prev_bound)*(rank-prev_count)/(count-prev_count))*1000
  prev_count=count;prev_bound=bound
 return prev_bound*1000 # +Inf bucket returns highest finite bound in Prometheus.

def summary():
 rows=[]
 for path in sorted(OUT.glob('*.json')):
  if path.name in ('environment.json','summary.json'):continue
  r=json.loads(path.read_text())
  if 'all' not in r:continue
  rows.append(dict(run=path.stem,n=r['all']['n'],p50_ms=r['all']['p50_ms'],p99_ms=r['all']['p99_ms'],p999_ms=r['all']['p999_ms'],max_ms=r['all']['max_ms'],
   success=r['success'],rejected_503=r['rejected_503'],errors=r['errors'],other_status=r['other_status'],scheduled=r['scheduled'],completed=r['completed'],
   ok_p99_ms=r['ok']['p99_ms'],lag_max_ms=r['lag']['max_ms'],server_p99_estimate_ms=p99_server(r)))
 (OUT/'summary.json').write_text(json.dumps(rows,indent=2)+'\n')
 text='run,n,p50_ms,p99_ms,p999_ms,max_ms,success,rejected_503,errors,lag_max_ms,server_p99_estimate_ms\n'
 text+='\n'.join(','.join(str(row[k]) for k in ['run','n','p50_ms','p99_ms','p999_ms','max_ms','success','rejected_503','errors','lag_max_ms','server_p99_estimate_ms']) for row in rows)+'\n'
 (OUT/'baseline.csv').write_text(text)
 for r in rows:
  print(f"{r['run']}: n={r['n']} p99={r['p99_ms']:.3f} ms 503={r['rejected_503']}")

 for group in ['a','b']:
  values=[r['p99_ms'] for r in rows if r['run'].startswith('baseline-'+group+'-')]
  if values:
   line=f"{group.upper()} p99: {min(values):.3f}..{max(values):.3f} ms\n"
   (OUT/('baseline-'+group+'-range.txt')).write_text(line)
   print(line,end='')

def main():
 OUT.mkdir(exist_ok=True)
 mode=sys.argv[1] if len(sys.argv)>1 else 'all'
 if mode=='summary':summary();return
 if mode=='tekshir':
  r=json.loads((OUT/'open-stall-1.json').read_text())
  # Incorrect observation origin: original wire durations discard scheduling lag.
  # More decisive omission: compare whole closed/open distributions, never synthesize missing data.
  c=json.loads((OUT/'closed-stall-1.json').read_text())
  if c['all']['p99_ms']<100 and c['all']['max_ms']>1000:
   print('XATO: p99 kichik, lekin max bir soniyadan katta')
   print('Tuzatish: open jadvali va barcha namunalarni solishtiring')
  else:raise RuntimeError('stall evidence differs: inspect natija JSON')
  return
 if mode not in ('baseline','omission','shed','all'):raise SystemExit('all | baseline | omission | shed | summary | tekshir')
 environment=machine()
 (OUT/'environment.json').write_text(json.dumps(environment,indent=2)+'\n')
 (OUT/(mode+'-environment.json')).write_text(json.dumps(environment,indent=2)+'\n')
 with tempfile.TemporaryDirectory(prefix='gb-10-03-build-') as d:
  tmp=pathlib.Path(d)
  call(['go','build','-o',str(tmp/'yuklab'),'./cmd/yuklab'])
  call(['go','build','-o',str(tmp/'yuk'),'./cmd/yuktest'])
  if mode in ('baseline','all'):
   for i in range(1,4):
    one(tmp,f'baseline-a-{i}','open')
    one(tmp,f'baseline-b-{i}','open')
  if mode in ('omission','all'):
   for i in range(1,4):
    one(tmp,f'closed-stall-{i}','closed',stall=True)
    one(tmp,f'open-stall-{i}','open',stall=True)
  if mode in ('shed','all'):one(tmp,'open-shed-1','open',stall=True,shed=True)
 summary()
if __name__=='__main__':main()
