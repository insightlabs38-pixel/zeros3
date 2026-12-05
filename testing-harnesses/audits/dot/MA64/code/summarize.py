import csv,re,statistics as st,sys
from pathlib import Path
mode=sys.argv[1]
modes={"wire":("ids-encode","ids-decode","layout","selected"),"feature":("feature-hint","feature-exact")}
rx=re.compile(r"BenchmarkMA64((?:NodeWire|Layout|Features)/\S+)\s+\d+\s+([\d.]+) ns/op(?:\s+([\d.]+) wire_B)?\s+(\d+) B/op\s+(\d+) allocs/op")
results={}
for i in range(1,5):
 for m in ("stock",*modes[mode]):
  raw=Path(f"raw/bench-{mode}-{m}-{i}.txt").read_text()
  assert raw.splitlines()[-1]=="PASS"
  for line in raw.splitlines():
   w=line.split()
   if not w or not w[0].startswith("BenchmarkMA64"):
    continue
   k=w[0][len("BenchmarkMA64"):]
   d=dict((unit,float(val)) for val,unit in zip(w[2::2],w[3::2]))
   results[i,m,k]=d["ns/op"],d.get("wire_B",0),d["B/op"],d["allocs/op"]
assert len(results)>0, "missing benchmark samples"
o=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
o.writerow(["case","variant","pairs","stock_ns","variant_ns","median_ratio","min_ratio","max_ratio","wire_B","stock_B","variant_B","stock_allocs","variant_allocs"])
for name in sorted({k[2] for k in results}):
 for v in modes[mode]:
  ps=[(results[i,"stock",name],results[i,v,name]) for i in range(1,5)]
  assert all(a[1]==b[1]==ps[0][0][1] for a,b in ps)
  r=[b[0]/a[0] for a,b in ps]
  m=lambda side,col:st.median(x[side][col] for x in ps)
  o.writerow([name,v,len(ps),m(0,0),m(1,0),*(round(x,4) for x in (st.median(r),min(r),max(r))),ps[0][0][1],m(0,2),m(1,2),m(0,3),m(1,3)])
