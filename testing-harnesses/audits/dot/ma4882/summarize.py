"""Report isolated native batch arms only after both stored lanes passed."""
import re,sys
from statistics import median
from pathlib import Path

root=Path(sys.argv[1] if len(sys.argv)>1 else 'ma4882')
assert (root/'run.exit').read_text().strip()=='0'
print("""# MA4882: v3 native batch capture and envelope ablation

Pinned original DF123/124 source, ext4, signed TLS HTTP/2.
Stock controls use known length to isolate copying from framing. All
arms retained the exact wire bytes, item statuses, receive order, and
near-limit accepted/refused behavior. Process metrics include the client.
Three rotating rounds per workload and lane.

| Lane | Work | Arm | Median allocation MB | Process CPU ms | Wall ms | Allocation/CPU/wall wins vs both stocks |
|---|---|---|---:|---:|---:|---|""")
for lane in ('focus','race'):
 log=(root/'raw'/f'owner-{lane}.log').read_text()
 assert '--- PASS: TestMA4882NativeBatchCaptureAndEmit' in log
 groups={}
 for x in re.findall(r'MA4882 work=(\d+) r=(\d+) arm=(\d+) bytes=(\d+) alloc=(\d+) cpu_ns=(\d+) ns=(\d+)',log):
    w,r,a,n,*v=map(int,x)
    assert (w,r,a) not in groups
    groups[w,r,a]=(n,v)
 assert len(groups)==30
 for work in range(2):
    n={g[0] for (w,r,a),g in groups.items() if w==work}
    assert len(n)==1
    size=n.pop()
    d={(r,a):groups[work,r,a][1] for r in range(3) for a in range(5)}
    for arm,label in ((0,'buffered'),(1,'adopt only'),(2,'envelope only'),(3,'both')):
        vv=[
             median(d[r,a][i] for r in range(3) for a in ([arm] if arm else [0,4]))/1e6 for i in range(3)]
        wins=' / '.join(f"{sum(d[r,arm][i]<min(d[r,0][i],d[r,4][i]) for r in range(3))}/3" for i in range(3)) if arm else 'controls'
        print(f"| {lane} | {size:,} B | {label} | {vv[0]:.3f} | {vv[1]:.3f} | {vv[2]:.3f} | {wins} |")
print("\nExperimental evidence only; no unsupported default or deployment recommendation.")
