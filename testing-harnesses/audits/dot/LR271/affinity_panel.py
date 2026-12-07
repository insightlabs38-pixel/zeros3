#!/usr/bin/env python3
"""Isolate CPU affinity using identical processes and exact replay products."""
from collections import defaultdict
from itertools import permutations
from pathlib import Path
from statistics import median
import csv
import hashlib
import math
import os
import re
import subprocess
import sys

root=Path(sys.argv[1]); raw=root/"lr271"/"raw"
src=root/"ma524"/"base"
binary=root/"ma524"/"raw"/"base.test"
allowed=sorted(os.sched_getaffinity(0))
assert len(allowed)>=2,"not enough allowed CPU IDs"
code={"inherit":None,"pin-low":allowed[0],"pin-high":allowed[-1]}
h=hashlib.file_digest(binary.open("rb"),"sha256").hexdigest()
ref=(root/"ma524"/"raw"/"binaries.sha256").read_text().splitlines()[0].split()[0]
assert h==ref
print(f"cpuIDs\t{','.join(map(str,allowed))}\nbaseBinarySHA256\t{h}",file=sys.stderr)
env=dict(os.environ,MA492_DATA=str(root/"ma492"/"data"),GOMAXPROCS="1")
identities=[]
summary=defaultdict(list)
for n,order in enumerate(permutations(code)):
    for policy in order:
        cp=code[policy]
        a=[]
        for r in range(2):
            cmd=["bash","-c",'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"',"_",str(binary),
                "-test.run",r'^TestMA524PhysicalFixed$/^(har-16-zstd[.]parquet|har-561-uncompressed[.]parquet|pa_none_plain[.]parquet)$',
                "-test.v","-test.count=1"]
            if cp is not None: cmd=["taskset","-c",str(cp)]+cmd
            p=subprocess.run(cmd,cwd=src,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
            (raw/f"{n}-{policy}-{r}.log").write_text(p.stdout)
            assert p.returncode==0
            rows=defaultdict(list); ids={}
            for l in p.stdout.splitlines():
                if "MA524 " not in l: continue
                x=dict(re.findall(r"(\w+)=([^\s]+)",l))
                if "input" in x:
                    ids[x["file"]]=tuple(x[k] for k in ("input","rep","recipe"))
                if "cell" in x:
                    assert int(x["reads"])==72
                    rr=rows[x["cell"],int(x["span"])]
                    assert len(rr)==int(x["repeat"])
                    rr.append((int(x["cpu_ns_op"]),int(x["alloc_B_op"])))
            assert len(ids)==3 and len(rows)==9 and all(len(v)==4 for v in rows.values())
            identities.append(ids)
            assert ids==identities[0]
            a.append(rows)
        for f,span in sorted(a[0]):
            c0,b0=(median(v[j] for v in a[0][f,span]) for j in (0,1))
            c1,b1=(median(v[j] for v in a[1][f,span]) for j in (0,1))
            summary[policy].append((f,span,n,c1/c0,b1/b0))
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(("policy","cells","medianAbsLogCPU","over8Pct","medianAbsLogAlloc"))
for k,v in summary.items():
    w.writerow((k,len(v),median(abs(math.log(x[3])) for x in v),
                   sum(abs(math.log(x[3]))>math.log(1.08) for x in v),
                   median(abs(math.log(x[4])) for x in v)))
with (raw/"pairs.tsv").open("w") as f:
    w=csv.writer(f,delimiter="\t",lineterminator="\n")
    w.writerow(("policy","file","n","pair","cpuRelative","allocationRelative"))
    w.writerows((policy,*t) for policy,v in summary.items() for t in v)
