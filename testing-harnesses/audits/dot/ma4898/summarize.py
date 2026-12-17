from pathlib import Path
from statistics import median
import re,sys

root=Path(sys.argv[1] if len(sys.argv)>1 else 'ma4898')
assert (root/'run.exit').read_text().strip()=='0'
print("""# MA4898: unchanged replication window liveness

An unchanged signed window of 15 wide objects in two real ext4
stores. The original full validation and object identity tests still
run before the experimental branch. The completed window was kept
live across a forced GC, then consumed through the native reporting
wrapper; all stats matched exactly. Mixed unchanged/changed planning
also matched commits, transfer needs and errors.

Live is the process HeapAlloc delta after GC while the plan is still
live, not peak heap, RSS, or total-allocation reduction. Measurements
include both loopback servers and client. CPU and wall cover planning
only. Two duplicate controls and five rotated rounds per lane.

| Lane | Arm | Live delta MB | Total allocated MB | Process CPU ms | Wall ms | Live wins vs both |
|---|---|---:|---:|---:|---:|---:|""")
for mode in ('focus','race'):
 log=(root/'raw'/f'owner-{mode}.log').read_text()
 assert "--- PASS: TestMA4898UnchangedNativePlanLiveness" in log
 d={}
 for row in re.findall(r'MA4898 n=(\d+) r=(\d+) arm=(\d+) refs=(\d+) live=(-?\d+) alloc=(\d+) cpu_ns=(\d+) ns=(\d+)',log):
  n,r,a,refs,*v=map(int,row)
  assert (r,a) not in d and n==15 and refs>=15000
  d[r,a]=v
 assert len(d)==15
 for arm,label in [(None,'descriptor controls'),(1,'aggregate')]:
  m=[median(d[r,k][j] for r in range(5) for k in ((0,2) if arm is None else (1,)))/1e6 for j in range(4)]
  won='controls' if arm is None else str(sum(d[r,1][0]<min(d[r,0][0],d[r,2][0]) for r in range(5)))+'/5'
  print(f'| {mode} | {label} | {m[0]:.3f} | {m[1]:.3f} | {m[2]:.3f} | {m[3]:.3f} | {won} |')
