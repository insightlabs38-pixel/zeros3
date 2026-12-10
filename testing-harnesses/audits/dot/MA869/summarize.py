from pathlib import Path
from collections import defaultdict

m=defaultdict(dict)
p={}
for line in (Path(__file__).parent/"raw/panel.log").read_text().splitlines():
    if "MA869 family=" in line:
        tokens=line.split("MA869 ",1)[1].split()
        x=dict(a.split("=",1) for a in tokens)
        k=x["family"],int(x["block"])
        v=x["mode"],x["phase"]
        assert v not in m[k]
        m[k][v]={a:int(x[a]) for a in ("ext4","chunk","apparent","files","n","input","authority")}
    if "MA869 policy " in line:
        x=dict(a.split("=",1) for a in line.split("MA869 policy ",1)[1].split())
        p[x["family"],int(x["block"])]=int(x["admitted"])
assert len(m)==len(p)==6
for (fam,size),v in sorted(m.items()):
    assert len(v)==9
    assert len({v[mode,"baseline"]["input"] for mode in ("cdc","policy","forced")})==1
    for phase in ("full","latest"):
        ref=v["cdc",phase]; assert ref["n"]==({"full":3,"latest":1}[phase])
        print(fam,size,phase, "admitted", p[fam,size], "CDC",ref)
        for mode in ("policy","forced"):
            z=v[mode,phase];assert z["n"]==ref["n"] and z["input"]==ref["input"]
            print(mode, z, *(f"{metric}_delta={z[metric]-ref[metric]:+d} ({100*(z[metric]/ref[metric]-1):+.2f}%)" for metric in ("ext4","chunk","apparent")))
