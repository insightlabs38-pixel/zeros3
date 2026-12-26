"""econ.py DIR: DF200's placement runs (DIR/ARM-SET-KIND-default.txt) as a table, and what their last state costs a month.
Modelled, not measured: bytes held and one whole read of an old generation a month, per TB of the pin's local bytes. Requests are left out: at 8 MiB and more an
object they are under 1% of the bytes' price a month. Remote prices as F57 noted them on 2026-12-24 (R2 read that day; S3 as last known, not checked), $ per GB-month
and per GB read back; local: a cloud SSD volume at 0.08 and a disk of one's own at 0.015, both assumed. DF200, 2026-12-26."""
import json,sys,os
d=sys.argv[1]
remote={"s3-std":(.023,0),"r2-std":(.0185,0),"r2-ia":(.010,.01),"s3-gir":(.004,.03)}
local={"ssd .08":.08,"disk .015":.015}
def row(a,s,k): return json.loads(open(f"{d}/{a}-{s}-{k}-default.txt").readline())
print("| set | local MB, end | byte-days | written by maintenance | CPU s | in the remote MB | all bytes |"); print("|"+"---|"*7)
R=[]
for s in ("sympy","botocore","pandas"):
    for k in ("tree","volume"):
        p,n=row("pin",s,k),row("new",s,k); R.append((s,k,p,n)); q=lambda f:n[f]/p[f]
        print(f"| {s} {k} | {p['alloc']/1e6:.1f} to {n['alloc']/1e6:.1f} ({q('alloc'):.2f}) | {q('byte_days'):.2f} | {q('written'):.2f} | {p['maint_cpu']:.0f} to {n['maint_cpu']:.0f} ({q('maint_cpu'):.2f}) | {n['remote']/1e6:.1f} | {(n['alloc']+n['remote'])/p['alloc']:.2f} |")
print("\nCost a month, new / pin; a generation read back is the remote's share of one of its generations\n")
print("| set | "+" | ".join(f"{l}, {r}" for l in local for r in remote)+" | even at remote/local price |"); print("|"+"---|"*(len(local)*len(remote)+2))
for s,k,p,n in R:
    gens=4 if s=="pandas" else 8
    c=[(n['alloc']*lp+n['remote']*(rp+rb/(gens-1)))/(p['alloc']*lp) for lp in local.values() for rp,rb in remote.values()]
    print(f"| {s} {k} | "+" | ".join(f"{x:.2f}" for x in c)+f" | {(p['alloc']-n['alloc'])/n['remote']:.2f} |")
