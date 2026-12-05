#!/usr/bin/env python3
"""Reproduce three independent residual-storage ablations."""
from pathlib import Path
import sys
source=Path(sys.argv[1]).read_text()
root=Path(sys.argv[2])
for mode in ("stock","capacity","packed","packed-capacity"):
    dst=root/mode
    dst.mkdir(parents=True,exist_ok=True)
    s=source
    def replace(a,b):
        global s
        assert s.count(a)==1,(mode,a[:70],s.count(a))
        s=s.replace(a,b)
    if "capacity" in mode:
        replace("\tfor i, c := range p.switchCost {\n\t\tif sign[i] == 2 {", """\tupper := prefix[n]
\tfor _, c := range p.switchCost {
\t\tif c != 0 { upper++ }
\t}
\tfor _, c := range sign[n:] {
\t\tif c != 0 { upper++ }
\t}
\tf.links = make([]lr39Link, 0, 2*upper)
\tfor i, c := range p.switchCost {
\t\tif sign[i] == 2 {""")
    if "packed" in mode:
        replace("v, next  int\n", "v, next  int32\n")
        replace("lr39Link{v, f.head[u], c}, lr39Link{u, f.head[v], 0}", "lr39Link{int32(v), int32(f.head[u]), c}, lr39Link{int32(u), int32(f.head[v]), 0}")
        replace("j = f.links[j].next", "j = int(f.links[j].next)")
        replace("append(f.q, a.v)", "append(f.q, int(a.v))")
        replace("f.work[u] = f.links[f.work[u]].next", "f.work[u] = int(f.links[f.work[u]].next)")
        replace("f.augment(a.v, t,", "f.augment(int(a.v), t,")
    (dst/"closure.go").write_text(s)
