from pathlib import Path
import os, subprocess
root=Path(__file__).resolve().parents[1]
os.chdir(root)
env=os.environ.copy()
env.update(GOTOOLCHAIN='go1.27.4', CGO_ENABLED='0', GOMAXPROCS='1')
evidence=root/'_rpc/evidence'
evidence.mkdir(exist_ok=True)
(root/'_rpc/bin').mkdir(exist_ok=True)
cpu=os.environ.get('RPC_CPU','2')
if int(cpu) not in os.sched_getaffinity(0): raise SystemExit('RPC_CPU ruxsat etilgan yadro bo‘lsin')
subprocess.run(['go','test','-c','-o','_rpc/bin/bench.test','./internal/stockrpc'],env=env,check=True)
(evidence/'muhit.txt').write_text(subprocess.check_output(['go','version'],env=env,text=True)+f'CGO_ENABLED=0 GOMAXPROCS=1 taskset={cpu}\n'+Path('/proc/loadavg').read_text())
handles={mode:(evidence/f'{mode}.txt').open('w') for mode in ('grpc','http')}
try:
 for i in range(10):
  for mode in (('grpc','http') if i%2==0 else ('http','grpc')):
   runenv=env.copy();runenv['RPC_BENCH']=mode
   subprocess.run(['taskset','-c',cpu,'_rpc/bin/bench.test','-test.run=^$', '-test.bench=^BenchmarkUnary$', '-test.benchmem', '-test.benchtime=300ms','-test.count=1'],env=runenv,stdout=handles[mode],stderr=subprocess.STDOUT,check=True)
finally:
 for h in handles.values():h.close()
with (evidence/'benchstat.txt').open('w') as out:
 subprocess.run(['tools/bin/benchstat','_rpc/evidence/grpc.txt','_rpc/evidence/http.txt'],stdout=out,stderr=subprocess.STDOUT,check=True)
subprocess.run(['go','version','-m','tools/bin/benchstat'],env=env,stdout=(evidence/'benchstat-version.txt').open('w'),check=True)
print('n=10; localhost; TLS yo‘q')
