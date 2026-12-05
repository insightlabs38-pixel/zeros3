#!/usr/bin/env python3
import csv,re,statistics as s,sys
from pathlib import Path
q=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
mode=sys.argv[1]
root=Path("raw")
if mode=="lookup":
 q.writerow(["family","variant","pairs","keys","frame_B_per_key","loose_ns_key","packed_ns_key","median_ratio","min_ratio","max_ratio","loose_alloc_B_key","packed_alloc_B_key","loose_allocs_key","packed_allocs_key"])
 rx=re.compile(r"BenchmarkLR40ExactLookups/(\S+)/(\S+)\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) frame_B/key\s+([\d.]+) keys/op\s+([\d.]+) ns/key\s+(\d+) B/op\s+(\d+) allocs/op")
 data={}
 for i in range(1,5):
  for m in ("loose","pack-open","pack-sorted","pack-hash"):
   b=(root/f"trace-lookup-{m}-{i}.txt").read_text()
   assert b.splitlines()[-1]=="PASS"
   for f,v,_,sz,key,ns,bl,al in rx.findall(b):
    assert v==m
    data[f,m,i]=(int(float(key)),float(sz),float(ns),int(bl)/float(key),int(al)/float(key))
 assert {x[0] for x in data}=={"df32","group-true","text-wide","ladder-wide"}
 for f in sorted({x[0] for x in data}):
  for m in ("pack-open","pack-sorted","pack-hash"):
   p=[(data[f,"loose",i],data[f,m,i]) for i in range(1,5)]
   assert all(a[:2]==b[:2]==p[0][0][:2] for a,b in p)
   r=[b[2]/a[2] for a,b in p]
   med=lambda j,c:s.median(x[j][c] for x in p)
   q.writerow([f,m,len(p),p[0][0][0],p[0][0][1],med(0,2),med(1,2),
               *[round(x,4) for x in (s.median(r),min(r),max(r))],med(0,3),med(1,3),med(0,4),med(1,4)])
elif mode=="bridge":
 q.writerow(["family","pairs","loose_ns","packed_ns","median_ratio","min_ratio","max_ratio","loose_alloc","packed_alloc","loose_calls","packed_calls","cache_hits","pack_reads","files","loose_B","pack_B","attach_ns","plan"])
 for f in ("df32","text-wide","ladder-wide"):
  p=[]
  for i in range(1,4):
   b=(root/f"bridge-{f}-{i}.txt").read_text()
   assert b.splitlines()[-1]=="PASS"
   rows=[dict(c.split("=",1) for c in z.split("LR40BRIDGE ",1)[1].split()) for z in b.splitlines() if "LR40BRIDGE " in z]
   assert len(rows)==2
   a,alt=sorted(rows,key=lambda x:x["mode"])
   assert a["mode"]=="loose" and alt["mode"]=="pack"
   assert a["family"]==alt["family"]==f
   assert all(a[k]==alt[k] for k in ("hits","plan","loose_bytes","pack_bytes"))
   p.append((a,alt))
  r=[int(b["ns"])/int(a["ns"]) for a,b in p]
  med=lambda j,k:s.median(int(x[j][k]) for x in p)
  q.writerow([f,3,med(0,"ns"),med(1,"ns"),*[round(x,4) for x in (s.median(r),min(r),max(r))],
        med(0,"alloc"),med(1,"alloc"),med(0,"mallocs"),med(1,"mallocs"),
        med(1,"hits"),med(1,"pack_reads"),med(1,"files"),med(1,"loose_bytes"),med(1,"pack_bytes"),med(1,"attach_ns"),p[0][1]["plan"]])
elif mode=="geometry":
 q.writerow(["family","method","target","original_files","original_B","pack_files","pack_B","encoded_pack_B","frames","exact"])
 src={}
 for z in (root/"verified-packs.txt").read_text().splitlines():
  token=next((w for w in ("LR40LOOSE","LR40PACK") if w in z),None)
  if token is None:continue
  row=dict(s.split("=",1) for s in z.split(token+" ",1)[1].split())
  f=row["family"]
  if token=="LR40LOOSE":src[f]=(row["entries"],row["alloc"]);continue
  q.writerow([f,row["method"],row["target"],*src[f],row["files"],row["alloc"],row["logical"],row["frames"],row["exact"]])
elif mode=="clean":
 fields=["family","group","policy","entries","live","live_frame_B","initial_B","punch_B","punch_runs","after_B","stock_charge_B","mask_B","compact_B","compact_write_B","compact_peak_B"]
 q.writerow(fields+["physical_reclaimed_B"])
 for z in (root/"verified-packs.txt").read_text().splitlines():
  if "LR40CLEAN " not in z:continue
  row=dict(s.split("=",1) for s in z.split("LR40CLEAN ",1)[1].split())
  observed=int(row["initial_B"])-int(row["after_B"])
  assert observed>=0
  q.writerow([row[k] for k in fields]+[observed])
else: raise SystemExit("bad summary mode")
