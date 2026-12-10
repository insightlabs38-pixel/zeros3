from pathlib import Path
from collections import defaultdict
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/panel.log").read_text().splitlines():
    if "MA878 family=" not in line:continue
    x=dict(p.split("=",1) for p in line.split("MA878 ",1)[1].split())
    m[x["family"]][x["mode"],x["phase"]]={i:int(x[i]) for i in ("input","n","ext4","chunk","raw","compressed","packed_live","packed_dead","authority")}
assert len(m)==3 and all(len(v)==12 for v in m.values())
for fam,v in sorted(m.items()):
    print(fam)
    for phase in ("full","cold","latest-cold"):
        ref=v["cdc",phase]
        print(" ",phase,"CDC",ref)
        for mode in ("future-price","current-price"):
            c=v[mode,phase]
            assert c["n"]==ref["n"] and c["input"]==ref["input"]
            print(" ",mode,c,"delta ext4",float(round(c["ext4"]/ref["ext4"]-1,4)),"delta chunk",round(c["chunk"]/ref["chunk"]-1,4))
