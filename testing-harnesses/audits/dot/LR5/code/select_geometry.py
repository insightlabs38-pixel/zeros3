"""Report the preregistered p95 <= 16 KiB oracle without changing the corpus."""
import csv
import sys
from collections import defaultdict

rows=defaultdict(list)
with open(sys.argv[1]) as f:
    for r in csv.DictReader(f,delimiter="\t"):
        rows[r["family"],r["mode"]].append(r)
print("family\tmode\tbaseline_64_B\tfits_64\tbest_eligible\tbest_B\tbest_p95_B\tdelta_pct")
for (family,mode),ls in sorted(rows.items()):
    base,= [r for r in ls if r["geometry"]=="64"]
    feasible=[r for r in ls if int(r["p95_selected_B"])<=16384]
    row=min(feasible,key=lambda r:int(r["archive_B"])) if feasible else None
    bs=int(base["archive_B"])
    ans= [family,mode,bs,int(base["p95_selected_B"])<=16384]
    if row is None: ans.extend(["none","-","-","-"])
    else:
        c=int(row["archive_B"])
        ans.extend([row["geometry"],c,row["p95_selected_B"],f"{100*(c/bs-1):.3f}"])
    print(*ans,sep="\t")
