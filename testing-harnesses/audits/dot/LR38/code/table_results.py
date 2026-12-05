"""Keep graph/hit identity gates separate from time and allocation ratios."""
import argparse,csv,re
from pathlib import Path
from statistics import median
ROOT=Path("raw")
def output(name,head,rows):
    with (ROOT/name).open("w",newline="") as f:
        csv.writer(f,delimiter="\t",lineterminator="\n").writerows([head.split(),*rows])
def record(filename,mark):
    lines=(ROOT/filename).read_text().splitlines()
    line=next(l for l in lines if mark+" " in l)
    return dict(re.findall(r"(\w+)=([^\s]+)",line))
def m(row,key):return median(float(r[key]) for r in row)
p=argparse.ArgumentParser()
p.add_argument("pairs",type=int)
p.add_argument("direct",type=int)
args=p.parse_args()
native=[]
for f in ("text-wide","binary-wide","ladder-wide","group-true"):
    data={}
    for variant in ("plain","interleaved","split"):
        a=[]
        for i in range(1,args.pairs+1):
            name=f"native-{f}-{variant}-{i}"
            row=record(name+".txt","LR38BLOCK")
            row.update(record(name+".rss","LR38RSS"))
            assert row["family"]==f and row["kib"]=="65536"
            a.append(row)
        data[variant]=a
    s=data["plain"]
    for variant in ("interleaved","split"):
        v=data[variant]
        ratios=[]
        for old,new in zip(s,v):
            for key in ("sig","work","verified","encodes"):
                assert old[key]==new[key],(f,variant,key,old,new)
            ratios.append(float(new["ns"])/float(old["ns"]))
        native.append([f,variant,args.pairs,m(s,"ns"),m(v,"ns"),round(median(ratios),4),round(min(ratios),4),round(max(ratios),4),
                       m(s,"alloc"),m(v,"alloc"),m(s,"peak_kib"),m(v,"peak_kib"),m(s,"encodes"),s[0]["sig"]])
output("compact-native-pairs.tsv","family variant pairs baseline_ns variant_ns med_ratio min_ratio max_ratio baseline_B variant_B baseline_rss_kib variant_rss_kib encodes graph_sha",native)
direct=[]
for mode in ("interleaved","split"):
    rows={}
    for i in range(1,args.direct+1):
        f=ROOT/f"direct-{mode}-{i}.txt"
        for axis,size,packed,ns,b,allocs in re.findall(r"BenchmarkLR38CompactIndex/(build|match)/(\d+)-(false|true)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",f.read_text()):
            rows.setdefault((axis,size,packed),[]).append(dict(ns=float(ns),v=int(b),a=int(allocs)))
    for axis,size in sorted(set((axis,size) for axis,size,_ in rows)):
        s,v=rows[(axis,size,"false")],rows[(axis,size,"true")]
        assert len(s)==len(v)==args.direct,(mode,axis,size,len(s),len(v),args.direct)
        ratios=[b["ns"]/a["ns"] for a,b in zip(s,v)]
        direct.append([mode,axis,size,args.direct,m(s,"ns"),m(v,"ns"),round(median(ratios),4),round(min(ratios),4),round(max(ratios),4),m(s,"v"),m(v,"v"),m(s,"a"),m(v,"a")])
output("compact-direct-pairs.tsv","layout axis base_bytes pairs dense_ns packed_ns med_ratio min_ratio max_ratio dense_B packed_B dense_allocs packed_allocs",direct)
