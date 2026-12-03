"""Read-only load against native full bozor API; DB must already be migrated by the owner."""
import concurrent.futures as cf
import json
import os
from pathlib import Path
import socket
import subprocess as sp
import tempfile
import time
import uuid
from measure import ROOT,OUT,ENV,wait,query,request,get

def main():
 for port in (18874,19074,19075):
  with socket.socket() as s:
   s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('127.0.0.1',port))
 database=os.environ.get('DATABASE_URL')
 if not database:raise SystemExit('DATABASE_URL yoʻq: avval faqat oʻz laboratoriya bazangizni migratsiya qiling')
 name='gb-10-01-api-prom-'+uuid.uuid4().hex[:10]
 proc=None;started=False
 with tempfile.TemporaryDirectory(prefix='gb-10-01-api-') as tmp:
  binary=Path(tmp)/'api'
  sp.run(['go','build','-o',str(binary),'./cmd/api'],cwd=ROOT,env=ENV,check=True)
  log=open(OUT/'api-server.log','w')
  try:
   proc=sp.Popen([str(binary)],cwd=ROOT,env=dict(ENV,DATABASE_URL=database,PORT='18874',BOZOR_METRICS_ADDR='127.0.0.1:19074'),stdout=log,stderr=log)
   wait('http://127.0.0.1:18874/health')
   sp.run(['docker','run','-d','--name',name,'--network','host','--tmpfs','/prometheus:rw,size=128m,mode=1777',
           '-v',f'{ROOT}/monitoring/prometheus.yml:/etc/prometheus/prometheus.yml:ro',
           'prom/prometheus:v3.16.0@sha256:e04987641b57704f408e31f6373ba4138ecf27cb4a165d24aabb6c38fddd0f06',
           '--config.file=/etc/prometheus/prometheus.yml','--storage.tsdb.path=/prometheus','--web.listen-address=127.0.0.1:19075'],stdout=sp.DEVNULL,check=True)
   started=True;wait('http://127.0.0.1:19075/-/ready')
   query('sum(bozor_http_requests_total{route="GET /health"})')
   healthy_error_rate=query('sum(rate(bozor_http_errors_total[1m])) or vector(0)')
   if healthy_error_rate!=0:raise RuntimeError('sogʻlom trafik uchun xatolar tezligi nol boʻlsin')
   for _ in range(10):
    status,_=request('/products/1')
    if status not in (200,404):raise RuntimeError(status)
   with cf.ThreadPoolExecutor(max_workers=40) as pool:statuses=list(pool.map(lambda _:request('/notification-preview')[0],range(80)))
   time.sleep(5)
   result={'full_api':True,'healthy_error_rate':healthy_error_rate,'products_requests':query('bozor_http_requests_total{route="GET /products/{id}",status="404"}'),
     'preview_requests':query('sum(bozor_http_requests_total{route="GET /notification-preview"})'),
     'preview_503':statuses.count(503),'errors':query('bozor_http_errors_total{route="GET /notification-preview"}')}
   (OUT/'api-smoke.json').write_text(json.dumps(result,indent=2)+'\n')
   (OUT/'api-metrics.txt').write_text(get('http://127.0.0.1:19074/metrics'))
   print(json.dumps(result),flush=True)
  finally:
   if proc is not None:
    proc.terminate()
    try:proc.wait(timeout=10)
    except sp.TimeoutExpired:proc.kill();proc.wait()
   if started:sp.run(['docker','rm','-f',name],check=True,stdout=sp.DEVNULL)
   log.close()
if __name__=='__main__':main()
