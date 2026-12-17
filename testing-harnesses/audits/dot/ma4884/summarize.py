from pathlib import Path
from statistics import median
import re,sys

root=Path(sys.argv[1] if len(sys.argv)>1 else "ma4884")
assert (root/"run.exit").read_text().strip()=="0"
print("""# MA4884: guarded envelope under multiplexed load

Independent mixed current and retained versions, missing items, escaped
metadata, 1 or 4 signed TLS HTTP/2 clients. Changed inputs, active guard
and adoption counters, closes and follow-up responses were exact in both
lanes. Two explicitly sized buffered duplicate controls. The small
response always remains on the buffered implementation.

| Lane | Reply bytes | Clients | Arm | Allocated MB | Process CPU ms | Wall ms | Wins (alloc/CPU/wall) |
|---|---:|---:|---|---:|---:|---:|---|""")
for lane in ("focus","race"):
 data=(root/f"raw/owner-{lane}.log").read_text()
 assert "--- PASS: TestMA4884GuardedNativeBatch" in data
 parse=r"MA4884 work=(\d+) clients=(\d+) r=(\d+) arm=(\d+) bytes=(\d+) alloc=(\d+) cpu_ns=(\d+) ns=(\d+)"
 dd={}
 for fields in re.findall(parse,data):
  w,c,r,a,n,*xs=map(int,fields)
  assert (w,c,r,a) not in dd
  dd[w,c,r,a]=n,xs
 assert len(dd)==48
 for w in range(2):
  for c in (1,4):
   d={(r,a):dd[w,c,r,a][1] for r in range(3) for a in range(4)}
   sizes={dd[w,c,r,a][0] for r in range(3) for a in range(4)}
   assert len(sizes)==1
   for a,k in enumerate(("buffered","envelope","envelope + adoption")):
    v=[median(d[r,arm][j] for r in range(3) for arm in ([a] if a else [0,3]))/1e6 for j in range(3)]
    wins=" / ".join(f"{sum(d[r,a][j]<min(d[r,0][j],d[r,3][j]) for r in range(3))}/3" for j in range(3)) if a else "controls"
    print(f"| {lane} | {next(iter(sizes)):,} | {c} | {k} | {v[0]:.3f} | {v[1]:.3f} | {v[2]:.3f} | {wins} |")
print("\nComparable local process measurements only; retain the early-close and\nexact wire guard in any clean patch. Neither default nor upstream merge.")
