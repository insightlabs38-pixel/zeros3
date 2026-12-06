"""Count exact prefix-array proofs and retained per-directory array charges."""
import argparse,csv,sys
from collections import defaultdict
from pathlib import Path
from statistics import median

p=argparse.ArgumentParser()
p.add_argument("logs",type=Path,nargs="+")
p.add_argument("--detail",action="store_true")
a=p.parse_args()
tab=chr(9)
w=csv.writer(sys.stdout,delimiter=tab,lineterminator="\n")
if a.detail:
    w.writerow(("workload","directory","lane","k0","classes","base_B","new_B","spill","routes","query_checks","max_width"))
else:
    w.writerow(("workload","lane","directories","classes","all_encoder_checks","query_checks","base_B","new_B","max_width","median_ratio_n_ge_512","worst_ratio_n_ge_512"))
for f in a.logs:
    cells=defaultdict(list)
    text=f.read_text()
    assert text.rstrip().endswith("\nPASS"),f
    for l in text.splitlines():
        if ": memory68" not in l:continue
        x=l.split(": memory68",1)[1].replace(chr(92)+"t",tab).strip().split(tab)
        name,lane=x[:2]
        k0,n,bb,nb,spill,routes,gets=map(int,x[2:9])
        hist=list(map(int,x[9].strip("[]").split()))
        assert n==sum(hist)
        width=max((i for i,q in enumerate(hist) if q),default=0)
        cells[lane].append((n,bb,nb,gets,width))
        if a.detail:
            w.writerow((f.stem,name,lane,k0,n,bb,nb,spill,routes,gets,width))
    if not a.detail:
        for lane,q in cells.items():
            rr=[b/a for n,a,b,_,_ in q if n>=512]
            classes=sum(x[0] for x in q)
            w.writerow((f.stem,lane,len(q),classes,classes,sum(x[3] for x in q),sum(x[1] for x in q),sum(x[2] for x in q),
                        max(x[4] for x in q),f"{median(rr):.6f}",f"{max(rr):.6f}"))
