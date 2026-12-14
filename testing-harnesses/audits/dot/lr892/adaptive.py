"""Extend exact LR890 discrete-event edges with failure-sensitive probes."""
from pathlib import Path
import hashlib
import json

base=Path(__file__).resolve().parents[1]/"lr890/retry_model.py"
raw=base.read_bytes()
assert hashlib.sha256(raw).hexdigest()=='50e4faacb6e6786490f9be579f62bc9b0068dd5e1240771bf7e586dbe43d067e'
source=raw.decode()
baseline,check,main=source.partition("\nfor case in CASES:")
assert check
n={}
exec(compile(baseline,str(base),"exec"),n)
orig=n["population"]
# Keep LR890's deterministic jitter and delivery times. Add two
# deliberately hard partial failure domains and one long 10-ms stream.
def population(case,shape,trial):
    seedcase="local-persistent-mixed" if case=="mixed-spread" else case
    if case in ("mixed-cluster","clear-after-burst"):
        seedcase="no-error"
    rows=orig(seedcase,shape,trial)
    out=[]
    for i,(s,o,f,j,d,h) in enumerate(rows):
        if case=="mixed-cluster" and i in (1,2,3,4,5,9,10,11):
            f,h=[True]*5,"local"
        if case=="clear-after-burst" and i<10:
            f,h=[True]*5,"local"
        if shape=="high-rate":
            s,o=i*10,i*10+o-s
        out.append((s,o,f,j,d,h))
    return out

src=baseline
needle='    events = []'
assert src.count(needle)==1
src=src.replace(needle,'''    adaptive = adaptive_options.get(mode)
    recent = []
    next_probe = 0
    events = []''')
src=src.replace("nonlocal tokens, tick, retry_tokens, retry_tick, sends",
                "nonlocal tokens, tick, retry_tokens, retry_tick, sends, next_probe")
needle="        if metered:"
assert src.count(needle)==1
src=src.replace(needle,'''        if adaptive:
            need, window, probe = adaptive
            recent[:] = [(seen, failed) for seen, failed in recent if t-seen < window]
            # Count only completed first alternates, never retries.
            obs = recent[-(need+1):]
            if len(obs) >= need and sum(failed for _,failed in obs) >= need:
                if t < next_probe:
                    abandon(i)
                    return
                next_probe = t + probe
        if metered:''')
needle="            n = attempts[i]\n            if not fails[n - 1]:"
assert src.count(needle)==1
src=src.replace(needle,'''            n = attempts[i]
            if adaptive and n == 1:
                recent.append((t,fails[0]))
            if not fails[n - 1]:''')
ns={}
exec(compile(src,str(base),"exec"),ns)
ns["adaptive_options"]={f"adaptive-{n}-{w}-{p}": (n,w,p) for n,w,p in [
    (3,160,45), (3,320,90), (5,160,45), (5,320,90)
]}
ns["population"]=population
ns["TRIALS"]=512
for case in ("no-error","independent-transient","mixed-spread","mixed-cluster","clear-after-burst","origin-outage"):
    for shape in ("staggered","burst","high-rate"):
        modes=["chain2","attempt2-chain8",*ns["adaptive_options"]]
        rows=[ns["summary"](case,shape,m) for m in modes]
        if case=="no-error":
            assert all(row["attempts"]==rows[0]["attempts"] and row["wins"]==rows[0]["wins"] for row in rows)
        if case=="origin-outage":
            assert all(row["wins"]==0 for row in rows)
        for row in rows:
            print(json.dumps(row,sort_keys=True))
