"""Count only real resident hits, joins, actual builds, and cross-phase rebuilds."""
from collections import Counter, defaultdict
from pathlib import Path
import csv
import sys

w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(["trace","phase","lookups","resident_hits","join","miss","builds","build_ns","rebuilds","rebuild_bytes","last_build_phase_diff","retained_peak","source_p95"])
for path in sys.argv[1:]:
    cnt=defaultdict(Counter)
    src=defaultdict(list)
    last={}
    with open(path) as f:
        for z in csv.DictReader(f,delimiter="\t"):
            e,k,p,s=(z[j] for j in ("event","id","phase","state"))
            c=cnt[p]; used=int(z["retained_bytes"]); size=int(z["bytes"])
            c["peak"]=max(c["peak"],used)
            if e=="A":
                c["lookups"]+=1
                c[s]+=1
                src[p].append(size)
            elif e=="B":
                c["builds"]+=1
                c["build_ns"]+=int(z["build_ns"])
                if k in last:
                    c["rebuilds"]+=1
                    c["rebuild_bytes"]+=size
                    c["last_build_phase_diff"]+=last[k]!=p
                last[k]=p
    for p,c in sorted(cnt.items()):
        lens=sorted(src[p])
        p95=lens[min(len(lens)-1,int(len(lens)*0.95))] if lens else 0
        w.writerow([Path(path).stem,p,*[c[k] for k in ("lookups","hit","join","miss","builds","build_ns","rebuilds","rebuild_bytes","last_build_phase_diff","peak")],p95])
