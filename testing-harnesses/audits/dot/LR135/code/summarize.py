from collections import defaultdict
from pathlib import Path
import statistics
import sys

def median(rs,k):
    return statistics.median(int(r[k]) for r in rs)

print("file\tprofile\twindow_KiB\tcount\tmedian_ms\tp87.5_ms\theap_B\tReaderAt_calls\tReaderAt_bytes\tremaining")
for f in sorted(Path(sys.argv[1]).glob("*.log")):
    g=defaultdict(list)
    for line in f.read_text().splitlines():
        words=line.split()
        if not words or words[0] not in ("LR135","MA207N","LR135CP"):
            continue
        d=dict(word.split("=",1) for word in words[1:])
        w=int(d["buf"])//1024 if "buf" in d else int(d.get("w",d.get("mode")))
        g[(int(d.get("profile","0")),w)].append(d)
    for (p,w),r in sorted(g.items()):
        nr=len(r)
        q=sorted(int(x["ns"]) for x in r)[max(0,(nr*7+7)//8-1)]/1e6
        heaps=median(r,"heap" if "heap" in r[0] else "bytes")
        calls=median(r,"calls") if "calls" in r[0] else ""
        by=median(r,"bytes") if "calls" in r[0] else ""
        print(f"{f.name}\t{p}\t{w}\t{nr}\t{median(r,'ns')/1e6:.4f}\t{q:.4f}\t{heaps:.0f}\t{calls}\t{by}\t{r[0].get('remaining','')}")
