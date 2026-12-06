from pathlib import Path
from statistics import median
import re,sys
d=Path(sys.argv[1]); cells={}
for l in (d/'bench.log').read_text().splitlines():
    if l.startswith('BenchmarkMA153/'):
        m=re.match(r'^BenchmarkMA153/(\d+)/(\d+)/([\w-]+)/(\w+)-\d+\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) B/op\s+([\d.]+) allocs/op',l)
        assert m,l
        n,reps,k,op,*xs=m.groups()
        cells.setdefault((int(n),int(reps),k,op),[]).append(tuple(map(float,xs)))
assert len(cells)==75,len(cells)
assert {len(v) for v in cells.values()}=={4}
M={k:tuple(map(median,zip(*v))) for k,v in cells.items()}
print('keys repeats variant operation median_ns paired ratio B allocs')
for n,reps,k,op in sorted(M):
    ns,b,c=M[n,reps,k,op]
    base=cells[n,reps,'hex',op]
    ratio=median(a[0]/q[0] for a,q in zip(cells[n,reps,k,op],base))
    print(n,reps,k,op,f'{ns:.2f}',f'{ratio:.3f}',f'{b:.0f}',f'{c:.0f}')
live={}
for l in (d/'parity.log').read_text().splitlines():
    if l.startswith('LIVE153\t'):
        _,n,rep,k,by=l.split()
        live.setdefault((int(n),k),[]).append(int(by))
assert len(live)==15 and {len(x) for x in live.values()}=={5}
print("keys variant additional_live_B B/key")
for (n,k),xs in sorted(live.items()):
    z=median(xs)
    print(n,k,z,f'{z/n:.2f}')
print("keys variant implied amortization hit probes per key (model, repeat=1)")
for n in (1024,16384,65536):
    for k in ('binary','freeze','slots'):
        dt=M[n,1,k,'build'][0]-M[n,1,'hex','build'][0]
        dq=M[n,1,'hex','hit'][0]-M[n,1,k,'hit'][0]
        print(n,k,f'{max(0,dt)/dq/n:.2f}' if dq>0 else 'no finite break-even')
