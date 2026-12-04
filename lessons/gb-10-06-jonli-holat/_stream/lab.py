#!/usr/bin/env python3
"""Only this lab's database, loopback process and measurement children are managed."""
import csv, json, os, pathlib, signal, socket, subprocess, sys, time
ROOT=pathlib.Path(__file__).resolve().parents[1]
STATE=ROOT/'_stream/runtime'; STATE.mkdir(exist_ok=True)
EVIDENCE=ROOT/'_stream/evidence'; EVIDENCE.mkdir(exist_ok=True)
ENV=os.environ | {'GOTOOLCHAIN':'go1.27.4','CGO_ENABLED':'0','DATABASE_URL':'postgres://bozor:bozor-lab@127.0.0.1:16063/bozor'}
URL='http://127.0.0.1:19166/orders/41/events'
def run(args,**kw):
 opts={"cwd":ROOT,"env":ENV,"check":True};opts.update(kw)
 return subprocess.run(args,**opts)
def build():
 for name in ('jonli','sseclient','streamcost'):
  run(['go','build','-o',str(STATE/name),'./cmd/'+name],cwd=(ROOT/'solution' if (ROOT/'solution').exists() else ROOT))
def binary(name,*args,**kw): return run([str(STATE/name),*args],**kw)
def stop():
 p=STATE/'pid'
 if p.exists():
  pid=int(p.read_text())
  try:
   # Validate ownership; a reused PID must never terminate an unrelated process.
   if pathlib.Path(f'/proc/{pid}/exe').resolve()==(STATE/'jonli').resolve():
    os.kill(pid,signal.SIGTERM)
    for _ in range(50):
     if not pathlib.Path(f'/proc/{pid}').exists():break
     time.sleep(.05)
  except ProcessLookupError: pass
  p.unlink()
def start():
 stop()
 log=(STATE/'server.log').open('w')
 p=subprocess.Popen([str(STATE/'jonli')],cwd=ROOT,env=ENV,stdin=subprocess.DEVNULL,stdout=log,stderr=log,start_new_session=True)
 (STATE/'pid').write_text(str(p.pid))
 for _ in range(100):
  try:
   with socket.create_connection(('127.0.0.1',19166),.1):return
  except OSError:
   if p.poll() is not None:raise RuntimeError((STATE/'server.log').read_text())
   time.sleep(.05)
 raise RuntimeError('server tayyor emas')
def cost():
 import urllib.request
 rows=[]
 soft=run(['sh','-c','ulimit -n'],capture_output=True,text=True).stdout.strip()
 print('ulimit -n:',soft)
 for n in (1000,5000,10000):
  # Fresh measured server for each N; load generator lives in a different process.
  server=subprocess.Popen([str(STATE/'jonli'),'-idle','-addr','127.0.0.1:0'],cwd=ROOT,env=ENV,stdout=subprocess.PIPE,text=True)
  holder=None
  try:
   line=server.stdout.readline().strip();address=line.split()[1]
   base='http://'+address
   def sample():
    with urllib.request.urlopen(base+'/cost',timeout=10) as r: data=json.load(r)
    status=pathlib.Path(f'/proc/{server.pid}/status').read_text()
    data['rss_kib']=int(next(x for x in status.splitlines() if x.startswith('VmRSS:')).split()[1])
    data['fds']=len(list(pathlib.Path(f'/proc/{server.pid}/fd').iterdir()))
    return data
   baseline=sample()
   holder=subprocess.Popen([str(STATE/'streamcost'),'-url',base+'/orders/41/events','-n',str(n)],cwd=ROOT,env=ENV,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
   ready=holder.stdout.readline().strip()
   if ready!=f'ready {n}':raise RuntimeError(ready+' '+holder.stderr.read())
   time.sleep(2)
   loaded=sample()
   holder.stdin.write('close\n');holder.stdin.flush()
   out,err=holder.communicate(timeout=30)
   if holder.returncode:raise RuntimeError(err)
   # Handler cleanup is observed, not assumed.
   for _ in range(100):
    after=sample()
    if after['goroutines']<=baseline['goroutines']+2 and after['fds']<=baseline['fds']+2:break
    time.sleep(.05)
   else:raise RuntimeError('idle handlerlar tugamadi')
   row={'connections':n,'goroutines':loaded['goroutines'],'rss_kib':loaded['rss_kib'],'fds':loaded['fds'],
    'baseline':baseline,'after_close':after,'rss_bytes_per_connection':round((loaded['rss_kib']-baseline['rss_kib'])*1024/n,1)}
   rows.append(row)
   print(f"N={n} goroutines={loaded['goroutines']} RSS/conn={row['rss_bytes_per_connection']} B fd={loaded['fds']}")
  finally:
   if holder and holder.poll() is None:holder.kill();holder.communicate()
   server.terminate()
   try:server.wait(timeout=5)
   except subprocess.TimeoutExpired:server.kill();server.wait()
 evidence={'toolchain':run(['go','version'],capture_output=True,text=True).stdout.strip(),'CGO_ENABLED':'0','ulimit_n':soft,'platform':os.uname().release,'samples':rows,'method':'fresh HTTP/1.1 server per N; separate client; baseline/loaded GC; 2s idle; post-close check; no DB/event workload'}
 (EVIDENCE/'cost.json').write_text(json.dumps(evidence,indent=2)+'\n')
 with (EVIDENCE/'cost.csv').open('w') as f:
  w=csv.writer(f);w.writerow(['N','goroutines','rss_kib','rss_B_per_conn','fd'])
  for row in rows:w.writerow([row['connections'],row['goroutines'],row['rss_kib'],row['rss_bytes_per_connection'],row['fds']])
 print('tozalandi: barcha o‘lchov ulanishlari')
def main():
 action=sys.argv[1]
 if action=='up':
  run(['docker','compose','up','-d','--wait','db'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
  build();binary('jonli','-mode','init');start();print('lokal SSE tayyor: 127.0.0.1:19166')
 elif action in ('pay','ship'):binary('jonli','-mode',action)
 elif action=='cut':
  # Start curl, read the first event, then explicitly kill the connection.
  p=subprocess.Popen(['curl','-sN',URL],stdout=subprocess.PIPE,text=True)
  event=[]
  try:
   for line in p.stdout:
    event.append(line)
    if line=='\n' and any(x.startswith('data:') for x in event):break
   if not any(x.startswith('id: 1') for x in event):raise RuntimeError('curl event 1 olmadi')
   (EVIDENCE/'before-cut.txt').write_text(''.join(event))
   p.terminate();p.wait(timeout=5)
   print('curl uzildi: event 1 o‘qilgan')
  finally:
   if p.poll() is None:p.kill();p.wait()
 elif action=='resume':binary('sseclient','-last','1')
 elif action=='client':binary('sseclient','-n','2')
 elif action=='broken':
  r=run([str(STATE/'sseclient'),'-url','http://127.0.0.1:19166/broken'],check=False,capture_output=True,text=True)
  print(r.stderr.strip())
  if r.returncode==0:raise RuntimeError('xato namoyishi yiqilmadi')
 elif action=='ws':binary('jonli','-mode','ws')
 elif action=='cost':cost()
 elif action=='cost-read':
  for row in json.loads((EVIDENCE/'cost.json').read_text())['samples']:
   print(f"{row['connections']} {row['goroutines']} {row['rss_bytes_per_connection']} {row['fds']}")
 elif action=='down':
  stop();run(['docker','compose','down','-v'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);print('tozalandi: gb1006 server va baza')
 else:raise SystemExit('up/pay/ship/cut/resume/client/broken/ws/cost/cost-read/down')
if __name__=='__main__':main()
