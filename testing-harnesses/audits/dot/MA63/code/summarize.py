import csv,re,statistics as s,sys
from pathlib import Path
lane = sys.argv[1]
variants={
 "scan":["scan"],
 "reader":["reader"],
 "scan-deep":["scan","scan-bulk","scan-batch"],
 "cache":["writer","buffer","encode-both","reserve"],
 "memo":["memo-exe","memo-meta","memo-both"],
}[lane]
rx=re.compile(r"BenchmarkMA63(?:Scan|CacheWrite|CacheRead|Memo)/(\S+)\s+\d+\s+([\d.]+) ns/op(?:\s+([\d.]+) binary_B)?\s+(\d+) B/op\s+(\d+) allocs/op")
all={}
for i in range(1,5):
    for v in ["stock",*variants]:
        for k,ns,binz,bl,al in rx.findall(Path(f"raw/bench-{lane}-{v}-{i}.txt").read_text()):
            all[v,i,k]=float(ns),int(bl),int(al),float(binz) if binz else 0
out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
out.writerow(["case","variant","pairs","stock_ns","variant_ns","med_ratio","min_ratio","max_ratio","stock_B","variant_B","stock_allocs","variant_allocs","stock_binary","variant_binary"])
for k in sorted({x[2] for x in all}):
 for v in variants:
    p=[(all["stock",i,k],all[v,i,k]) for i in range(1,5)]
    r=[b[0]/a[0] for a,b in p]
    m=lambda idx,j:s.median(x[idx][j] for x in p)
    out.writerow([k,v,len(p),m(0,0),m(1,0),*(round(x,4) for x in (s.median(r),min(r),max(r))),m(0,1),m(1,1),m(0,2),m(1,2),m(0,3),m(1,3)])
