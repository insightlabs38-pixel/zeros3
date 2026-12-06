import argparse,csv,sys
from pathlib import Path
from statistics import median

p=argparse.ArgumentParser()
p.add_argument("base",type=Path)
p.add_argument("lanes",nargs="+",type=Path)
p.add_argument("--full",action="store_true")
a=p.parse_args()

def read(path):
    data=path.read_text(encoding="utf-8").strip()
    if not data.endswith("\nPASS"):
        raise SystemExit(f"nonpassing proof {path}")
    out={}
    for l in data.splitlines():
        if ": ix116" not in l:
            continue
        r=l.split(": ix116",1)[1].replace("\\t","\t").strip().split("\t")
        assert len(r)==11,r
        k=tuple(r[:2])
        assert k not in out,k
        out[k]=(tuple(r[2:8]),tuple(map(int,r[8:])))
    assert out
    return out

base=read(a.base)
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
if a.full:
    w.writerow(("lane","asset","stage","base_live","new_live","base_alloc","new_alloc","base_objects","new_objects"))
else:
    w.writerow(("lane","stage","assets","median_live_ratio","median_alloc_ratio","median_objects_ratio","max_live_ratio","max_alloc_ratio"))
for lane in a.lanes:
    got=read(lane)
    if base.keys()!=got.keys():
        raise SystemExit(f"missing cases: {lane}")
    cells={}
    for key,(wire,metrics) in base.items():
        newWire,new=got[key]
        if wire!=newWire:
            raise SystemExit(f"{lane}: index wire/work difference {key}: {wire} != {newWire}")
        cells.setdefault(key[1],[]).append([b/c if c else 1.0 for c,b in zip(metrics,new)])
        if a.full:
            w.writerow([lane.stem,*key,*[x for pair in zip(metrics,new) for x in pair]])
    if not a.full:
        for k,vs in cells.items():
            v=list(zip(*vs))
            w.writerow([lane.stem,k,len(vs),*[f"{median(x):.5f}" for x in v],f"{max(v[0]):.5f}",f"{max(v[1]):.5f}"])
    print(f"{lane.name}: {len(got)} exact candidate receipts",file=sys.stderr)
