#!/usr/bin/env python3
"""Local, bounded experiment. Own child processes, Docker name and temporary TSDB only."""
import concurrent.futures as cf
import http.client
import json
import os
from pathlib import Path
import socket
import subprocess as sp
import sys
import tempfile
import time
import urllib.parse
import urllib.request
import uuid

ROOT=Path(__file__).resolve().parents[1]
OUT=ROOT/'_video'/'evidence'
OUT.mkdir(exist_ok=True)
ENV=dict(os.environ,GOTOOLCHAIN='go1.27.4',CGO_ENABLED='0')
def get(url):
 with urllib.request.urlopen(url,timeout=10) as r:return r.read().decode()
def query(q):
 end=time.monotonic()+15
 while True:
  data=json.loads(get('http://127.0.0.1:19075/api/v1/query?'+urllib.parse.urlencode({'query':q})))
  if data['status']=='success' and len(data['data']['result'])==1:return float(data['data']['result'][0]['value'][1])
  if time.monotonic()>=end:raise RuntimeError(data)
  time.sleep(.25)
def wait(url):
 end=time.monotonic()+25
 while time.monotonic()<end:
  try:return get(url)
  except Exception:time.sleep(.1)
 raise RuntimeError('tayyor boʻlmadi: '+url)
def request(path):
 c=http.client.HTTPConnection('127.0.0.1',18874,timeout=5)
 t=time.perf_counter();c.request('GET',path);r=c.getresponse();r.read();elapsed=time.perf_counter()-t;c.close()
 return r.status,elapsed

def run(mode,kind,binary):
 # Refuse to claim a port already owned by another task.
 for port in (18874,19074,19075):
  with socket.socket() as s:
   s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('127.0.0.1',port))
 name='gb-10-01-prom-'+uuid.uuid4().hex[:10]
 proc=None;started=False
 with tempfile.TemporaryDirectory(prefix='gb-10-01-prom-') as tmp:
  cfg=Path(tmp)/'prometheus.yml'
  cfg.write_text('global:\n  scrape_interval: 1s\n  scrape_timeout: 1s\nscrape_configs:\n  - job_name: bozor\n    static_configs:\n      - targets: ["127.0.0.1:19074"]\n')
  os.chmod(tmp,0o755);cfg.chmod(0o644)
  log=open(OUT/f'{kind}-{mode}-server.log','w')
  try:
   proc=sp.Popen([str(binary),'-usul',mode],stdin=sp.PIPE,stdout=log,stderr=log,env=ENV)
   wait('http://127.0.0.1:19074/metrics')
   sp.run(['docker','run','-d','--name',name,'--network','host','--tmpfs','/prometheus:rw,size=256m,mode=1777',
           '-v',f'{cfg}:/etc/prometheus/prometheus.yml:ro','prom/prometheus:v3.16.0@sha256:e04987641b57704f408e31f6373ba4138ecf27cb4a165d24aabb6c38fddd0f06',
           '--config.file=/etc/prometheus/prometheus.yml','--storage.tsdb.path=/prometheus',
           '--web.listen-address=127.0.0.1:19075'],check=True,stdout=sp.DEVNULL)
   started=True;wait('http://127.0.0.1:19075/-/ready');time.sleep(2)
   if kind=='hist':
    values=[];begin=time.monotonic()
    with cf.ThreadPoolExecutor(max_workers=8) as pool:
     futures=[]
     for i in range(2600):
      time.sleep(max(0,begin+i/40-time.monotonic()))
      futures.append(pool.submit(request,'/delay'))
     for f in futures:
      status,elapsed=f.result()
      if status!=204:raise RuntimeError(status)
      values.append(elapsed)
    time.sleep(2)
    base='bozor_http_request_duration_seconds_bucket{route="GET /delay",status="204"}'
    queries={f'p{q}':f'histogram_quantile({q/100}, sum by (le) (rate({base}[1m])))' for q in (50,99)}
    ordered=sorted(values)
    result={'mode':mode,'requests':len(values),'load_rps':40,'load_seconds':65,
      'client_p50_ms':ordered[int(.5*len(values))-1]*1000,'client_p99_ms':ordered[int(.99*len(values))-1]*1000,
      **{k+'_ms':query(q)*1000 for k,q in queries.items()},'queries':queries}
    # Same prior-module gate and notice dependency. Concurrent burst causes genuine load shedding.
    with cf.ThreadPoolExecutor(max_workers=40) as pool:statuses=list(pool.map(lambda _:request('/notification-preview')[0],range(80)))
    time.sleep(2)
    result['preview_503']=statuses.count(503)
    result['errors']=query('bozor_http_errors_total{route="GET /notification-preview"}')
    result['preview_requests']=query('sum(bozor_http_requests_total{route="GET /notification-preview"})')
    result['requests_per_second']=query('sum(rate(bozor_http_requests_total{route="GET /delay",status="204"}[1m]))')
    (OUT/f'hist-{mode}-metrics.txt').write_text(get('http://127.0.0.1:19074/metrics'))
    (OUT/f'hist-{mode}-client-ms.json').write_text(json.dumps([v*1000 for v in values]))
   else:
    # Warm runtime and transport identically before the process-memory baseline.
    with cf.ThreadPoolExecutor(max_workers=8) as pool:list(pool.map(lambda _:request('/products/0'),range(100)))
    time.sleep(2)
    rss0=query('process_resident_memory_bytes')
    with cf.ThreadPoolExecutor(max_workers=8) as pool:
     list(pool.map(lambda i:request('/products/'+str(i)),range(10000)))
    time.sleep(3)
    q='count({__name__=~"bozor_http_.*",route=~".*products.*"})'
    result={'mode':mode,'paths':10000,'series':query(q),'rss_before_mib':rss0/2**20,'rss_after_mib':query('process_resident_memory_bytes')/2**20,'series_query':q}
    (OUT/f'card-{mode}-tsdb.json').write_text(get('http://127.0.0.1:19075/api/v1/status/tsdb'))
   (OUT/f'{kind}-{mode}.json').write_text(json.dumps(result,indent=2)+'\n')
   print(json.dumps(result),flush=True)
  except Exception:
   if started:(OUT/f"{kind}-{mode}-prom-error.log").write_text(sp.run(["docker","logs",name],capture_output=True,text=True).stdout+sp.run(["docker","logs",name],capture_output=True,text=True).stderr)
   raise
  finally:
   if started:sp.run(['docker','rm','-f',name],check=True,stdout=sp.DEVNULL)
   if proc is not None:
    if proc.stdin:proc.stdin.close()
    try:proc.wait(timeout=5)
    except sp.TimeoutExpired:proc.kill();proc.wait()
   log.close()

if __name__=='__main__':
 kind=sys.argv[1] if len(sys.argv)>1 else 'hist'
 if kind not in ('hist','card'):raise SystemExit('hist yoki card')
 with tempfile.TemporaryDirectory(prefix='gb-10-01-bin-') as tmp:
  binary=Path(tmp)/'lab'
  sp.run(['go','build','-o',str(binary),'./cmd/metrikalab'],cwd=ROOT,env=ENV,check=True)
  for mode in (('yomon','yaxshi') if kind=='hist' else ('xom','yaxshi')):run(mode,kind,binary)
