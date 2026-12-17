from pathlib import Path
from collections import defaultdict
import re,sys,statistics
root=Path(sys.argv[1])
assert (root/"run.exit").read_text().strip()=="0"
s=(root/"raw/probe.log").read_text()
assert s.count("\nPASS\n")==1
rows=defaultdict(dict)
for l in s.splitlines():
    if "LR1196 rate=" not in l: continue
    v={k:int(x) for k,x in re.findall(r"(\w+)=(\d+)",l)}
    q=(v["rate"],v["clients"])
    key=(v["r"],v["arm"])
    assert key not in rows[q]
    rows[q][key]=v
assert set(rows)=={(r,c) for r in (100,400,1000) for c in (1,4)}
print("|Mbit/s|Clients|Arm|Payload bytes|Alloc MB|CPU ms|Burst wall ms|Writer creates (six bursts)|Peak active median|Wins alloc / CPU / wall|")
print("|---:|---:|---|---:|---:|---:|---:|---:|---:|---|")
for (r,c),series in sorted(rows.items()):
    assert set(series)=={(j,a) for j in range(6) for a in range(4)}
    for j in range(6):
        a,b,g,h=[series[j,q] for q in (0,3,1,2)]
        assert a["bytes"]==b["bytes"] and g["bytes"]==h["bytes"]<a["bytes"]
        assert all(1<=series[j,q]["peak"]<=c for q in range(4))
    for arm,name in [(None,"raw controls"),(1,"combined pool"),(2,"early writer release")]:
        arms=(0,3) if arm is None else (arm,)
        v=[series[j,a] for j in range(6) for a in arms]
        def med(k):
            return statistics.median(x[k] for x in v)
        w=["%d/6"%sum(series[j,arm][k]<min(series[j,i][k] for i in (0,3)) for j in range(6)) for k in ("alloc","cpu_ns","ns")] if arm else []
        print(f"|{r}|{c}|{name}|{med('bytes'):,.0f}|{med('alloc')/1e6:.3f}|{med('cpu_ns')/1e6:.3f}|{med('ns')/1e6:.3f}|{sum(x['writer_new'] for x in v)}|{med('peak'):.1f}|{' / '.join(w) if w else 'controls'}|")
