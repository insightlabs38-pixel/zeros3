import sys
import csv
from pathlib import Path
from collections import defaultdict
from statistics import median, mean

runs=defaultdict(list)
for file in sorted(Path(sys.argv[1]).glob("run-*.log")):
    ls=file.read_text().splitlines()
    if not ls or ls[-1]!="PASS":
        continue
    rows=[dict(w.split("=",1) for w in l.split()[1:]) for l in ls if l.startswith("LR136OPEN ")]
    assert len(rows)>0
    k=tuple(rows[0][q] for q in ("format","work","policy"))+(int(rows[-1]["at"]),)
    for r in rows:
        for j in ("at","rem","pre_rows","chk_ns","chk_B","checkpoints","write_ns",*[f"{x}{i}" for x in ("open","heap") for i in range(3)]):
            r[j]=int(r[j])
        r["ms"]=median(r[f"open{i}"] for i in range(3))/1e6
        r["heap_MB"]=median(r[f"heap{i}"] for i in range(3))/1e6
    runs[k].append(rows)
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(["format","work","policy","ops","seeds","epochs","restart_ms_uniform","last_restart_ms","last_heap_MB","tail_B","dirty_rows_before_last","checkpoint_count","checkpoint_MB","checkpoint_ms","put_ms","equal_time_restarts"])
for k,g in sorted(runs.items()):
    def last(q):
        return median(rows[-1][q] for rows in g)
    costs=[r["ms"] for rows in g for r in rows]
    avg=mean(costs)
    stock=runs.get((k[0],k[1],"stock",k[3]),[])
    delta=mean(r["ms"] for rs in stock for r in rs)-avg if stock else 0
    saved=round(last("chk_ns")/1e6/delta,2) if k[2]!="stock" and delta>0 and last("chk_ns")>0 else ""
    w.writerow([*k,len(g),len(costs),round(avg,4),round(last("ms"),4),round(last("heap_MB"),4),last("rem"),last("pre_rows"),last("checkpoints"),round(last("chk_B")/1e6,6),round(last("chk_ns")/1e6,4),round(last("write_ns")/1e6,4),saved])
