from pathlib import Path
from statistics import median
import csv
import re
import sys
R=Path("raw")
def emit(name,head,rows):
    with (R/(name+".tsv")).open("w",newline="") as f:
        csv.writer(f,delimiter="\t",lineterminator="\n").writerows([head.split(),*rows])
def bench(stem,k,i):
    s=(R/f"{stem}-{k}-{i}.txt").read_text()
    out={}
    for label,t,b,a in re.findall(r"BenchmarkMA60(?:Survivors|HolderKeyBaseline|HolderKeyNative)/([0-9a-z-]+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",s):
        out[label]=(float(t),int(b),int(a))
    return out
def compare(a,b):
    r=[z[0]/x[0] for x,z in zip(a,b)]
    med=lambda a,i: median(x[i] for x in a)
    return [len(a),med(a,0),med(b,0),round(median(r),4),round(min(r),4),round(max(r),4),med(a,1),med(b,1),med(a,2),med(b,2)]
def native():
    data=[]
    for f in ("small-8192","text-wide","group-true"):
        base=[];new=[]
        for i in range(1,4):
            rows=[]
            for p in ("native-stock","native-patch"):
                z=(R/f"native-{f}-{p}-{i}.txt").read_text()
                l=next(x for x in z.splitlines() if "MA60NATPART " in x)
                d=dict(re.findall(r"(\w+)=([^\s]+)",l));rows.append(d)
            for col in "sha nodes comps partitions loops".split():
                assert rows[0][col]==rows[1][col],(f,col,rows)
            base.append(tuple(int(rows[0][k]) for k in ("ns","B","allocs")))
            new.append(tuple(int(rows[1][k]) for k in ("ns","B","allocs")))
        data.append([f,rows[0]["nodes"],rows[0]["comps"],rows[0]["partitions"],*compare(base,new),rows[0]["sha"]])
    emit("native-partition-pairs","family nodes components partitions pairs stock_ns candidate_ns ratio min_ratio max_ratio stock_B candidate_B stock_allocs candidate_allocs sha",data)
def syn():
    for stem,modes,title in (("surv",("surv-stock","prefix","cut","survivor"),"survivor-pairs"),("key",("surv-stock","holder"),"holder-pairs")):
        allr={m:[bench(stem,m,i) for i in range(1,5)] for m in modes}
        data=[]
        for key in allr["surv-stock"][0]:
            for m in modes[1:]:
                a=[x[key] for x in allr["surv-stock"]]
                b=[x[key] for x in allr[m]]
                data.append([key,m,*compare(a,b)])
        emit(title,"case mode pairs stock_ns candidate_ns ratio min_ratio max_ratio stock_B candidate_B stock_allocs candidate_allocs",data)
if len(sys.argv)>1 and sys.argv[1]=="native":native()
else:syn()
