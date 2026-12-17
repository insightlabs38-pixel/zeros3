"""Summarize exact loopback bursts and writer/collector attribution."""
from pathlib import Path
from collections import defaultdict
import re,sys,statistics
root=Path(sys.argv[1])
assert (root/"run.exit").read_text().strip()=="0"
s=(root/"raw/probe.log").read_text()
assert s.count("\nPASS\n")==1
rows=defaultdict(dict)
for l in s.splitlines():
    if "LR1198 gc=" not in l: continue
    row={k:int(x) for k,x in re.findall(r"(\w+)=(\d+)",l)}
    q=tuple(row[k] for k in ("gc","rate","clients"))
    key=(row["r"],row["arm"])
    assert key not in rows[q]
    rows[q][key]=row
assert set(rows)=={(g,r,c) for g in (35,150) for r in (0,100,400,1000) for c in (1,4)}
print("|GC%|Mbit/s (0 unpaced)|Clients|Arm|Bytes|Alloc MB|CPU ms|Wall ms|New writers|GC cycles|Peak active|Paired wins alloc/CPU/wall|")
print("|---:|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---|")
for (gc,r,c),series in sorted(rows.items()):
    assert set(series)=={(j,a) for j in range(6) for a in range(5)}
    for j in range(6):
        raw,pooled,early,pre,control=[series[j,a] for a in range(5)]
        assert raw["bytes"]==control["bytes"]==144452*c
        assert pooled["bytes"]==early["bytes"]==pre["bytes"]==61633*c
        assert all(1<=v["peak"]<=c for v in (raw,pooled,early,pre,control))
        assert raw["writer_new"]==pre["writer_new"]==control["writer_new"]==0
    for arm,name in [(None,"raw"),(1,"combined"),(2,"early"),(3,"preencoded")]:
        arms=(0,4) if arm is None else (arm,)
        v=[series[j,a] for j in range(6) for a in arms]
        md=lambda k:statistics.median(x[k] for x in v)
        total=lambda k:sum(x[k] for x in v)
        w=[str(sum(series[j,arm][k]<min(series[j,i][k] for i in (0,4)) for j in range(6))) for k in ("alloc","cpu_ns","ns")] if arm else []
        print(f"|{gc}|{r}|{c}|{name}|{md('bytes'):,.0f}|{md('alloc')/1e6:.3f}|{md('cpu_ns')/1e6:.3f}|{md('ns')/1e6:.3f}|{total('writer_new')}|{total('gc_count')}|{md('peak'):.1f}|{' / '.join(w) if w else 'controls'}|")
