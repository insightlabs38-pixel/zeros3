"""Compare per-object and cross-object feedback on the LR892 schedule model."""
from pathlib import Path
import hashlib
import json

here=Path(__file__).resolve()
prior=here.parents[1]/"lr892/adaptive.py"
raw=prior.read_bytes()
assert hashlib.sha256(raw).hexdigest()=='27c6a0b99cd6c3d0e067317a1b47118938994dfce0cc4392a4cc3eed4ca08ba4'
text=raw.decode()
pre,mark,rest=text.partition("\nns={}\n")
assert mark
outer={"__file__":str(prior)}
exec(compile(pre,str(prior),"exec"),outer)
p=outer["src"]
extra="""_sample=adaptive_options.get(mode)
    scoped=scope_options.get(mode)
    local_probe={}
    adaptive = _sample or (scoped[:3] if scoped else None)"""
p=p.replace('adaptive = adaptive_options.get(mode)',extra)
p=p.replace('for seen, failed in recent if t-seen < window','for seen, failed, group in recent if t-seen < window')
p=p.replace('[(seen, failed) for seen, failed, group in recent','[(seen, failed, group) for seen, failed, group in recent')
anchor="""            if len(obs) >= need and sum(failed for _,failed in obs) >= need:
                if t < next_probe:
                    abandon(i)
                    return
                next_probe = t + probe"""
assert p.count(anchor)==1
p=p.replace(anchor,"""            bad = [g for _,failed,g in obs if failed]
            if len(obs)>=need and len(bad)>=need and (not scoped or len(set(bad))>=scoped[3]):
                if t < next_probe:
                    abandon(i)
                    return
                next_probe = t + probe
            if scoped and scoped[4]:
                g=owner_group[i]
                local=[failed for _,failed,k in recent if k==g][-3:]
                if len(local)==3 and all(local):
                    if t < local_probe.get(g,0):
                        abandon(i)
                        return
                    local_probe[g]=t+probe""")
p=p.replace("recent.append((t,fails[0]))","recent.append((t,fails[0],owner_group[i]))")
e={}
exec(compile(p,str(prior),"exec"),e)
e["adaptive_options"]={"global-unscoped":(3,160,45)}
e["scope_options"]={"global-two-objects":(3,160,45,2,False),"scope-and-cross-object":(3,160,45,2,True)}
e["TRIALS"]=512
e["population"]=outer["population"]
for case in ("no-error","mixed-cluster","origin-outage","clear-after-burst"):
    for pattern in ("single-bad","two-bad","disjoint"):
        def owners(case,pattern):
            affected = set(range(24)) if case=="origin-outage" else set(range(10)) if case=="clear-after-burst" else {1,2,3,4,5,9,10,11} if case=="mixed-cluster" else set()
            return [f"bad-{i%(1 if pattern=='single-bad' else 2)}" if i in affected and pattern!="disjoint" else f"obj-{i}" for i in range(24)]
        e["owner_group"]=owners(case,pattern)
        for shape in ("staggered","high-rate"):
            rows=[e["summary"](case,shape,m) for m in ("chain2","attempt2-chain8","global-unscoped",*e["scope_options"])]
            if case=="origin-outage":assert all(row["wins"]==0 for row in rows)
            if case=="no-error":assert all(row["attempts"]==rows[0]["attempts"] and row["wins"]==rows[0]["wins"] for row in rows)
            for row in rows:
                row["object_pattern"]=pattern
                print(json.dumps(row,sort_keys=True))
