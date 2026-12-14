#!/usr/bin/env python3
"""Bound migration sample heap by smaller native receipts; not RSS or latency."""
import json
from pathlib import Path
root=Path(__file__).resolve().parent.parent
a=json.loads((root/"ma2957/raw/result.json").read_text())
b=json.loads((root/"ma2958/raw/result.json").read_text())
obs=[]
for lane,g in a["lanes"].items():
    n=int(lane[1:])
    x=g["2"]
    obs.append((n,x["serialized"],*x["heap_delta_bytes"]))
assert sorted(n for n,*_ in obs)==[512,2048,4096]
target=b["metrics"]["67108864"]
size=target["serialized"]
rows={}
for i,label in enumerate(("retained","direct")):
    ratios=[h[i]/z for n,z,*h in obs]
    low,high=round(size*min(ratios)),round(size*max(ratios))
    native=target["heap_delta_bytes"][i]
    rows[label]={"per_serialized_byte":[min(ratios),max(ratios)],
                 "bounds_bytes":[low,high],"actual_bytes":native,
                 "observed_in_bounds":low<=native<=high,
                 "relative_to_nearest_bound":native/(low if native<low else high if native>high else native)}
caps={}
for cap in (4<<20,8<<20,16<<20,32<<20):
    frame_bytes=size//16384
    n=min(cap//(frame_bytes+24),16383)
    moved_bytes=16383*frame_bytes
    extra=moved_bytes-n*frame_bytes
    caps[str(cap)]={"uniform_prefix_records":n,"logical_reread_bytes":extra,
                    "calls_to_reread":16383-n,
                    "logical_reread_fraction":extra/moved_bytes}
print(json.dumps({"training_deltas":obs,"holdout_records":16384,"results":rows,"prefix_model":caps},indent=2))
