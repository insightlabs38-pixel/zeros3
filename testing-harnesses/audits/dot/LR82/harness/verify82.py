#!/usr/bin/env python3
"""Verify fixed-size no-eviction replay against native cache counters."""
import json,sys
from pathlib import Path
from replay82 import Grouped
p=Path(sys.argv[1]);s=Path(sys.argv[2])
rows=[json.loads(l) for l in s.read_text().splitlines()]
want={x["Pass"]:x for x in rows}
cache=Grouped(65000,"lru")
stage="cold"
page_reads=0
prior=0
for l in p.read_text().splitlines():
    if l.startswith("P82\t"):
        _,name,i,n=l.split("\t")
        cache.touch(name,int(i),int(n));page_reads+=1
    if 'disk/synthetic/0:0/disk/'+stage in l and '"Pass":"'+stage+'"' in l:
        native=want[stage]
        print("native_page_parity",stage,page_reads,cache.writes-prior,native['DiskHits'],native['DiskWrites'],sep="\t")
        assert page_reads==native['DiskHits']+native['DiskWrites']
        assert cache.writes-prior==native['DiskWrites']
        assert not cache.evfiles
        if stage=="restart":break
        prior=cache.writes;page_reads=0;stage="restart"
else:raise ValueError("did not see both native passes")
