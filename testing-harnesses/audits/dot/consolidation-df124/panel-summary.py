import json,re,statistics,sys
from pathlib import Path
p=Path(sys.argv[1])
pat=re.compile(r'^(Benchmark\S+?)\s+\d+\s+([\d.]+) ns/op[^\n]*?\s+(\d+) B/op\s+(\d+) allocs/op',re.M)
rounds=[]
for n in (1,2,3):
 a,b,c=({m[0].rsplit('-',1)[0]:tuple(map(float,m[1:])) for m in pat.findall("\n".join((p/f"panel{suffix}-{n}-{z}.txt").read_text() for suffix in ("","-store")))} for z in "abc")
 assert a.keys()==b.keys()==c.keys() and len(a)==4,(n,a.keys(),b.keys(),c.keys())
 rounds.append((a,b,c))
M=statistics.median
stats={}
for k in rounds[0][0]:
 stats[k]={
  "stock_median_ns_allocbytes_allocs":[M(d[k][i] for a,b,c in rounds for d in (a,c)) for i in range(3)],
  "candidate_median_ns_allocbytes_allocs":[M(b[k][i] for a,b,c in rounds) for i in range(3)],
  "stock_flank_relative_spread":[round(abs(a[k][0]-c[k][0])/M((a[k][0],c[k][0])),4) for a,b,c in rounds],
  "candidate_timing_wins_against_both":sum(b[k][0]<min(a[k][0],c[k][0]) for a,b,c in rounds),
 }
print(json.dumps(stats,indent=2,sort_keys=True))
