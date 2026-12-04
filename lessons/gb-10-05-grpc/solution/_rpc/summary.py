from pathlib import Path
import re, statistics, sys
root=Path(__file__).resolve().parents[1]
for mode,label in [('grpc','gRPC'),('http','JSON HTTP')]:
 rows=re.findall(r'^BenchmarkUnary\S*\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) B/op\s+([\d.]+) allocs/op', (root/f'_rpc/evidence/{mode}.txt').read_text(),re.M)
 if len(rows)!=10:raise SystemExit('O‘lchov o‘nta namunadan iborat bo‘lsin')
 if sys.argv[1]=='latency':print(f'{label}: {statistics.median(float(r[0]) for r in rows)/1000:.2f} us/op')
 else:print(f'{label}: {statistics.median(float(r[2]) for r in rows):.0f} allocs/op')
