import csv,re,statistics as s,sys
from pathlib import Path
m=sys.argv[1]
out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
def line(path,tag):
 p=Path(path)
 a=p.read_text().splitlines()
 assert a[-1]=="PASS",(p,a[-10:])
 b=[dict(re.findall(r"([a-zA-Z_]+)=([^ ]+)",z.split(tag+" ",1)[1])) for z in a if tag+" " in z]
 assert len(b)==1,(p,b)
 return b[0]
def medianrange(z):
 return tuple(round(a,4) for a in (s.median(z),min(z),max(z)))
if m=="status":
 p={}
 for i in range(1,6):
  for alt in ("scan","index"):
   f=Path(f"raw/bench-status-{alt}-{i}.txt")
   r=f.read_text().splitlines()
   assert r[-1]=="PASS"
   for z in r:
    w=z.split()
    if not w or not w[0].startswith("BenchmarkMA65Statuses/"):continue
    n=int(w[0].split("/")[1])
    p[n,i,alt]={unit:float(val) for val,unit in zip(w[2::2],w[3::2])}
 out.writerow(("rows","pairs","scan_ns","index_ns","paired_ns","min","max","scan_B","index_B","scan_allocs","index_allocs"))
 for n in sorted({a[0] for a in p}):
  x=[(p[n,i,"scan"],p[n,i,"index"]) for i in range(1,6)]
  val=lambda j,k:s.median(q[j][k] for q in x)
  out.writerow((n,len(x),val(0,"ns/op"),val(1,"ns/op"),*medianrange([b["ns/op"]/a["ns/op"] for a,b in x]),val(0,"B/op"),val(1,"B/op"),val(0,"allocs/op"),val(1,"allocs/op")))
elif m=="baseline":
 out.writerow(("family","procs","changes","applied","bridges","retired","written","prepared","batches","potential_reads","duplicate","read_calls","potential_B","duplicate_B","read_B","apply_ns","alloc_B","records","record_B","rec"))
 for f in ("df32","text-wide","ladder-wide","binary-wide"):
  a,b=[line(f"raw/baseline-{f}-{p}.txt","MA65NATIVE") for p in (1,2)]
  k=("family","changes","applied","bridges","retired","written","records","record_B","samples","rec")
  assert all(a[z]==b[z] for z in k),(a,b)
  for x in (a,b):
   out.writerow([x[k] for k in ("family","procs","changes","applied","bridges","retired","written","prepared","batches","potential_reads","duplicate","read_calls","potential_B","duplicate_B","read_B","ns","alloc_B","records","record_B","rec")])
elif m=="native":
 variant=sys.argv[2]; max_i=int(sys.argv[3]); sets=sys.argv[4:]
 out.writerow(("family","procs","pairs","stock_apply_ns","variant_apply_ns","apply_ratio","min","max","stock_B","variant_B","stock_allocs","variant_allocs","stock_reads","variant_reads","stock_source_B","variant_source_B","duplicate_read_B","prepared","applied","plan","record"))
 for f,proc in (s.rsplit(":",1) for s in sets):
  p=[]
  for i in range(1,max_i+1):
   a,b=[line(f"raw/cmp-{variant}-{f}-{proc}-{n}-{i}.txt","MA65NATIVE") for n in ("stock",variant)]
   k=("family","procs","changes","applied","bridges","retired","written","prepared","batches","scheduled","potential_reads","potential_B","duplicate","duplicate_B","records","record_B","samples","schedule","plan","rec")
   assert all(a[z]==b[z] for z in k),(f,i,a,b)
   if variant in ("status","positions","inventory","pieces","stock") or proc=="1":
    assert all(a[z]==b[z] for z in ("read_calls","read_B")),(a,b)
   else:
    for k,l,d in (("read_calls","read_calls","duplicate"),("read_B","read_B","duplicate_B")):
     assert 0<=int(a[k])-int(b[l])<=int(a[d]),(a,b)
   p.append((a,b))
  val=lambda j,k:s.median(int(x[j][k]) for x in p)
  t=medianrange([int(b["ns"])/int(a["ns"]) for a,b in p])
  av=p[0][0]
  out.writerow((f,proc,len(p),val(0,"ns"),val(1,"ns"),*t,*(val(j,k) for k in ("alloc_B","allocs","read_calls","read_B") for j in range(2)),av["duplicate_B"],av["prepared"],av["applied"],av["plan"],av["rec"]))
else:raise ValueError(m)
