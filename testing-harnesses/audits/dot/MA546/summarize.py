#!/usr/bin/env python3
"""Verify identical replay roots/work and report mirrored CPU/alloc pairs."""
from collections import defaultdict
from pathlib import Path
import re
from statistics import median
import sys

raw, name = Path(sys.argv[1]), sys.argv[2]
pairs = int(sys.argv[3]) if len(sys.argv) > 3 else 2
assert pairs in (2, 4)
sets = ("base", "native", "alias", "compact") if name in ("MA515", "MA518", "MA524", "MA522") else ("base", "native")
identities=[]
records={}
for v in sets:
    p=0
    roots=defaultdict(dict)
    out=defaultdict(lambda:defaultdict(list))
    for line in (raw/f"{v}.bench.log").read_text().splitlines():
        if line=="PASS":
            p+=1
            continue
        if name not in line: continue
        kv=dict(re.findall(r"(\w+)=([^\s]+)",line))
        if "input" in kv:
            assert kv["file"] not in roots[p]
            roots[p][kv["file"]]=tuple(kv[k] for k in ("input","rep","recipe"))
        if "physical-check" in line:
            assert int(kv["preads"])>0
        if "cell" in kv:
            ss=out[p][kv["cell"],int(kv["span"])]
            assert int(kv["reads"])==72 and int(kv["repeat"])==len(ss)
            ss.append(tuple(int(kv[k]) for k in ("cpu_ns_op","wall_ns_op","alloc_B_op","allocs_op")))
    assert p==pairs and roots[0] and all(roots[0]==roots[j] for j in range(pairs))
    assert all(out[0].keys()==out[j].keys() for j in range(pairs))
    assert set(out[0])=={(file, n) for file in roots[0] for n in (1024,4096,65536)}
    assert all(len(c)==4 for pp in out.values() for c in pp.values())
    identities.append(roots[0])
    records[v]=out
assert all(r==identities[0] for r in identities)
print("file\tn\tmetric\tbase\tnative"+"".join(f"\t{v}Pair{j}" for v in sets[1:] for j in range(pairs)))
for f,n in sorted(records["base"][0]):
    for i,k in enumerate(("cpu_ns_op","wall_ns_op","alloc_B_op","allocs_op")):
        rows=[[tuple(r[i] for r in records[run][j][f,n]) for j in range(pairs)] for run in sets]
        base=[median(x) for x in rows[0]]
        assert all(x>0 for x in base)
        comparisons=[f"{median(x)/base[j]:.6f}" for row in rows[1:] for j,x in enumerate(row)]
        print(f,n,k,median(sum(rows[0], ())),median(sum(rows[1], ())),*comparisons,sep="\t")
print(f"exact measured ranges: {len(sets)*pairs*len(records['base'][0])*4*72}",file=sys.stderr)
