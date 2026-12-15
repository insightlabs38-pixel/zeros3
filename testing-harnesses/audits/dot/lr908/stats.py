from pathlib import Path
import re,statistics
raw=Path(__file__).resolve().parent/"raw"
rows={}
for i in range(3):
    for arm in "abc":
        p=raw/f"{i}-{arm}.log"
        found=0
        for m in re.finditer(r"LR908 exact name=([^ ]+) bytes=(\d+) round=\d+ arm=\d+ chunks=(\d+) ns=(\d+) pipe=(\d+) gated=(\d+) physical=(\d+)",p.read_text()):
            name,n,ch,ns,pipe,gate,physical=m.groups()
            assert pipe=="1"
            row=(int(n),int(ch),int(physical),int(gate),int(ns)/1e6)
            rows.setdefault(name,{})[i,arm]=row
            found+=1
        assert found==4
for name,d in rows.items():
    assert len(d)==9 and len({v[:3] for v in d.values()})==1
    phase=[statistics.median(d[i,a][4] for i in range(3)) for a in "abc"]
    paired=[100*(d[i,'b'][4]/min(d[i,'a'][4],d[i,'c'][4])-1) for i in range(3)]
    print(name,tuple(round(x,2)for x in phase),tuple(round(x,2)for x in paired),
          "bytes",d[0,'b'][2],"gate_counts",[d[i,'b'][3]for i in range(3)])
