from pathlib import Path
from collections import defaultdict
from statistics import median
import re
root=Path(__file__).resolve().parent
samples=defaultdict(list)
for line in (root/"out/panel.txt").read_text().splitlines():
    m=re.search(r'workers=(\d+) sample-every=(\d+) sharded=(true|false) operations=\d+ wall=([\d.]+)(µs|ms|s) allocated=(\d+)',line)
    if m:
        p,c,v,n,u,a=m.groups()
        samples[(int(p),int(c),v)].append((float(n)*{"µs":.001,"ms":1,"s":1000}[u],int(a)))
assert len(samples)==32 and all(len(v)==3 for v in samples.values())
out=["workers\tcadence\tatomic_ms\tsharded_ms\tatomic_alloc\tsharded_alloc"]
for p,c in sorted({(p,c) for p,c,_ in samples}):
    a,b=[[median(x[i] for x in samples[p,c,v]) for i in (0,1)] for v in ("false","true")]
    out.append(f"{p}\t{c}\t{a[0]:.3f}\t{b[0]:.3f}\t{a[1]}\t{b[1]}")
(root/"out/medians.tsv").write_text("\n".join(out)+"\n")
