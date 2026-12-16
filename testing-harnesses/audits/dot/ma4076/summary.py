"""Summarize actual native trajectory scope, not LR970 oracle bytes."""
from pathlib import Path
import re

D=Path(__file__).resolve().parent
for phase in ("focus","race"):
    rows={}
    log=(D/"raw"/f"{phase}.log").read_text()
    assert log.count("MA4076 exact:")==3
    for line in log.splitlines():
        marker="MA4076 family="
        if marker not in line:continue
        values=dict(re.findall(r"([a-z0-9_]+)=([a-zA-Z0-9_-]+)",line.split("MA4076 ",1)[1]))
        k=(values.pop("family"),values.pop("mode"))
        assert k not in rows
        rows[k]={n:int(v) for n,v in values.items()}
    families=("olmo","pythia","smol")
    modes=("cdc","stock-no-zn7","stock")
    assert set(rows)=={(f,m) for f in families for m in modes},rows
    print(f"[{phase}] family mode physical_bytes logical_bytes ratio_vs_cdc offered_zn7 kept_zn7 applied")
    for f in families:
        base=rows[f,"cdc"]["alloc"]
        for m in modes:
            r=rows[f,m]
            assert r["alloc"]>0 and r["alloc"]%512==0
            print(f,m,r["alloc"],r["logical"],f"{r['alloc']/base:.3f}",r["zn7_options"],r["zn7_containers"],r["applied"])
