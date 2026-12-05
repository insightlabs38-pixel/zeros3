import csv,re,statistics as s
from pathlib import Path
o=csv.writer(__import__("sys").stdout,delimiter="\t",lineterminator="\n")
o.writerow(("kind","case","variant","pairs","stock_live_B_per","variant_live_B_per","paired_ratio","min","max","count","accounted_B_per"))
vset=("stock","inline","inline-copy-roll","scatter-groups-bounded")
samples={}
for i in range(1,4):
 for v in vset:
  p=Path(f"raw/resident-{v}-{i}.txt");r=p.read_text().splitlines();assert r[-1]=="PASS",(p,r[-5:])
  for l in r:
   if "MA66LIVE" not in l:continue
   instr=l.split("MA66LIVE",1)[1]
   kind=instr.split()[0].lower();d=dict(re.findall(r"(\w+)=([^ ]+)",instr))
   k=d["family"] if kind=="index" else d["len"]+"/"+d["related"]
   samples[k,kind,v,i]=d
for k,kind in sorted({(k,kind) for k,kind,v,i in samples}):
 for v in vset[1:]:
  p=[(samples[k,kind,"stock",i],samples[k,kind,v,i]) for i in range(1,4)]
  c="indexes" if kind=="index" else "lists"
  assert all(a[c]==b[c] and (kind=="index" or a["features"]==b["features"]) for a,b in p)
  stock=[int(a["live_B"])/int(a[c]) for a,b in p];alt=[int(b["live_B"])/int(b[c]) for a,b in p]
  rat=[y/x for x,y in zip(stock,alt)]
  o.writerow((kind,k,v,len(p),round(s.median(stock),1),round(s.median(alt),1),*[round(x,4) for x in (s.median(rat),min(rat),max(rat))],p[0][0][c],p[0][1].get("accounted_B","")))
