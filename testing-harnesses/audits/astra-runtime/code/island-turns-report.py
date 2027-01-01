"""Compare within each balanced block. Print every CPU and disk-read byte
observation. Report disk bytes directly even when advice was
ignored. Latency ratios summarize run quantiles, never pooled requests."""
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
print("shape case mode n cpu wall first95 p99 heap hits/op hitKB/op splits/op decodedKB/op packKB/op preads/op diskKB/run diskNonzero cpuRatios diskKB")
for path in sys.argv[1:]:
    rows=defaultdict(dict)
    layout=set()
    start=cost=None
    passed=after=0
    for line in Path(path).read_text().splitlines():
        v=dict(x.split("=",1) for x in line.split() if "=" in x)
        if line.startswith("set="):shape=v["set"]
        if line.startswith("order="):
            assert start is None
            start=v
            layout.add((v["resident"],v["charged"]))
        if line.startswith("mechanism "):
            assert cost is None and start
            cost=v
        if line.startswith("case="):
            assert cost and start and start["spec"]==v["case"]
            key=(int(start["step"]),v["case"])
            arm=(int(start["order"]),int(start["mode"]))
            n=int(key[1].split("/")[-1])
            if key[0]<2:
                assert int(cost["scans"])==(n if arm[1] else 0)
            if arm[1]!=2:assert int(cost["keptGap"])==0
            assert arm not in rows[key]
            rows[key][arm]={k:float(z) for k,z in {**v,**cost}.items() if k!="case"}
            start=cost=None
        passed+=line=="PASS"
        after+=line.startswith("probe=after")
    assert len(layout)==1 and passed==after==1 and len(rows)==3 and start is cost is None
    for (step,spec),a in sorted(rows.items()):
        assert len(a)==32
        n=int(spec.split("/")[-1])
        for mode in (0,1,2,3):
            rec=[a[i,mode] for i in range(8)]
            def ratios(k):
                return [v[k]/a[i,1][k] for i,v in enumerate(rec)]
            def avg(k,scale=1):
                return median(v[k]/n/scale for v in rec)
            disk=[v["diskR"]/1000 for v in rec]
            print(shape,spec,mode,len(rec),*(f"{median(ratios(k)):.3f}" for k in ("cpuUSop","wallMS","first95","p99","heapBop")),
                *(f"{x:.2f}" for x in [avg("hits"),avg("hitB",1000),avg("keptGap"),avg("decoded",1000),avg("packBop",1000)*n,avg("preads")*n,median(disk)]),
                sum(x>0 for x in disk),",".join(f"{x:.2f}" for x in ratios("cpuUSop")),",".join(f"{x:.1f}" for x in disk))
