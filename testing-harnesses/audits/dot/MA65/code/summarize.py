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
if m in ("status","metakernel","metakernel-clean"):
 kernel="status" if m=="status" else ("meta-clean" if m.endswith("-clean") else "meta")
 modes=("scan","index") if m=="status" else ("marshal","size")
 name="Statuses" if m=="status" else "DeltaMetadata"
 p={}
 for i in range(1,6):
  for alt in modes:
   f=Path(f"raw/bench-{kernel}-{alt}-{i}.txt")
   r=f.read_text().splitlines()
   assert r[-1]=="PASS"
   for z in r:
    w=z.split()
    if not w or not w[0].startswith("BenchmarkMA65"+name+"/"):continue
    n=int(w[0].split("/")[1])
    p[n,i,alt]={unit:float(val) for val,unit in zip(w[2::2],w[3::2])}
 out.writerow(("rows","pairs",modes[0]+"_ns",modes[1]+"_ns","paired_ns","min","max",modes[0]+"_B",modes[1]+"_B",modes[0]+"_allocs",modes[1]+"_allocs"))
 for n in sorted({a[0] for a in p}):
  x=[(p[n,i,modes[0]],p[n,i,modes[1]]) for i in range(1,6)]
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
elif m in ("cold","hybrid"):
 variant="meta" if m=="cold" else "hybrid"
 families=("df32","text-wide") if m=="cold" else ("text-wide","ladder-wide")
 out.writerow(("family","pairs","stock_ns","alt_ns","ratio","min","max","stock_B","alt_B","stock_allocs","alt_allocs","stock_prepared","alt_prepared","retained_hits","held_B","encodes","plan","record"))
 for f in families:
  pairs=[]
  for i in range(1,4):
   files=[f"raw/{m}-{f}-{v}-{i}.txt" for v in ("stock",variant)]
   n=[line(q,"MA65NATIVE") for q in files]
   if m=="cold":
    key=("plan","schedule","read_calls","read_B","prepared","written","applied","rec")
    x=[line(q,"MA65COLD") for q in files]
    assert x[0]["encodes"]==x[1]["encodes"]
    ys=[dict(z,alloc_B=z["bytes"]) for z in x]
    r=[dict(reused="-",held_B="-",normalized=z["plan"]) for z in n]
   else:
    key=("written","applied","failed","rec","read_calls","read_B","sample","records")
    key=tuple(k for k in key if k in n[0])
    r=[line(q,"MA65RETAIN") for q in files]
    assert all(r[0][k]==r[1][k] for k in ("held_B","held","pruned","reused","normalized")),(n,r)
    assert int(n[1]["prepared"])>0 and int(n[0]["prepared"])==0
    ys=[dict(z,encodes="-") for z in n]
   assert all(n[0][k]==n[1][k] for k in key),(n,r)
   pairs.append((ys,n,r))
  v=lambda j,k:s.median(int(q[0][j][k]) for q in pairs)
  h=pairs[0]
  out.writerow((f,len(pairs),v(0,"ns"),v(1,"ns"),*medianrange([int(q[0][1]["ns"])/int(q[0][0]["ns"]) for q in pairs]),v(0,"alloc_B"),v(1,"alloc_B"),v(0,"allocs"),v(1,"allocs"),h[1][0]["prepared"],h[1][1]["prepared"],h[2][0]["reused"],h[2][0]["held_B"],h[0][0]["encodes"],h[2][0]["normalized"],h[1][0]["rec"]))
else:raise ValueError(m)
