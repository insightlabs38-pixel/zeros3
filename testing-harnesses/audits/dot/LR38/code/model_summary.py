"""Condense exact native traces and the cost/headroom results without pretending they are tests."""
from pathlib import Path
from statistics import median
import csv,sys
from cache_model import ingest
rows=list(csv.DictReader(open("raw/model-results.tsv"),delimiter="\t"))
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(["trace","builds","repeat_builds","resident_hits","joins","unique","stock_cost_ns","no_retain_cost_ns","infinite_cost_ns","oracle_regret_room_pct_upper","oracle_feasible_room_pct_lower","best_policy","best_delta_pct","policies_better"])
for f in sorted(Path("tmp/traces").glob("*-p1-*.tsv")):
    n=ingest(f)
    a=[r for r in rows if r["trace"]==f.stem and r["budget_mib"]=="48" and r["objective"]=="recompute_estimate"]
    s=next(r for r in a if r["policy"]=="lru")
    base=int(s["eval_cost_ns"])
    all_cost=sum(n.costs[k] for k,_ in n.access)
    lower=all_cost-int(s["relax_cost_upper_saved_ns"])
    feasible=all_cost-int(s["floor_feasible_cost_saved_ns"])
    b=min(a,key=lambda z:int(z["eval_cost_ns"]))
    pct=lambda z:round(100*(1-z/base),3)
    w.writerow([f.stem,s["builds"],int(s["builds"])-len(n.sizes),s["native_hits"],s["joins"],s["unique"],base,all_cost,sum(n.costs.values()),pct(lower),pct(feasible),b["policy"],pct(int(b["eval_cost_ns"])),sum(int(z["eval_cost_ns"])<base for z in a)])
