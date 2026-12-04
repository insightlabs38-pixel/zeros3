"""Summarize the exact native matrix without dropping unfavorable lanes."""
import re
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys

p=Path(sys.argv[1])
timing=defaultdict(dict)
lane_rx=re.compile(r"pair=(\d+) version=(\w+)")
case_rx=re.compile(r"BenchmarkLR5NativeMatch/(\S+)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op")
for l in (p/"bench.txt").read_text().splitlines():
    if m:=lane_rx.fullmatch(l): pair,v=m.groups()
    if m:=case_rx.match(l):
        name,ns,mem,alloc=m.groups()
        timing[name,v][int(pair)] = (float(ns),int(mem),int(alloc))
size={}
for v in ("base","depth8","long8","long16"):
    for l in (p/f"qual-{v}.log").read_text().splitlines():
        m=re.search(r"SIZE (\S+) (\S+) dict=(\w+) logical=(\d+) frame_bytes=(\d+) raw=(\d+) compressed_sha=(\w+) source_sha=(\w+)",l)
        if m:
            split,n,ds,logical,packed,raw,_enc,src=m.groups()
            size[f"{split}/{n}/dict-{ds}",v]=int(logical),int(packed),int(raw),src
assert size and timing
print("variant\tlane\tbase_ns\tnew_ns\tpaired_pct\tmin_pct\tmax_pct\tbase_B_op\tnew_B_op\tbase_allocs\tnew_allocs\tlogical_B\tbase_frame_B\tnew_frame_B\tframe_pct\tbase_raw\tnew_raw")
for name,v in sorted(timing):
    if v=="base": continue
    base,cand=timing[name,"base"],timing[name,v]
    assert len(base)==len(cand)==5,(name,v,base,cand)
    assert base.keys()==cand.keys()
    bs,cs=size[name,"base"],size[name,v]
    assert len(bs[-1])==64 and bs[::3]==cs[::3],(name,v,bs,cs)
    assert bs[0]==cs[0]
    deltas=[100*(cand[i][0]/base[i][0]-1) for i in base]
    b,c=[list(map(median,zip(*x.values()))) for x in (base,cand)]
    print(f"{v}\t{name}\t{b[0]:g}\t{c[0]:g}\t{median(deltas):.1f}\t{min(deltas):.1f}\t{max(deltas):.1f}\t{b[1]}\t{c[1]}\t{b[2]}\t{c[2]}\t{bs[0]}\t{bs[1]}\t{cs[1]}\t{100*(cs[1]/bs[1]-1):.3f}\t{bs[2]}\t{cs[2]}")
assert set(timing)==set(size)
