"""Summarize the native receipt without conflating payload with allocation."""
from pathlib import Path
import json,re,sys
p=Path(sys.argv[1])
names=("workers","roots","units","maxgroup","duplicate_frame_bytes",
       "unit_encoded_bytes","logical_before","logical_after","physical_before","physical_after")
labels=re.compile(r"LR905 exact "+r" ".join(re.escape(k)+r"=(\d+)" for k in names)+r"$")
rows=[]
for line in p.read_text().splitlines():
    m=labels.search(line)
    if not m:
        continue
    d=dict(zip(names,map(int,m.groups()),strict=True))
    assert 0<d["units"]<=d["roots"] and 0<d["duplicate_frame_bytes"]<=d["unit_encoded_bytes"]<=d["logical_before"]
    assert d["physical_before"] and d["physical_after"]
    d.update(unit_overhead_bytes=d["unit_encoded_bytes"]-d["duplicate_frame_bytes"],
             encoded_b_per_root=round(d["unit_encoded_bytes"]/d["roots"],2),
             physical_delta_after_seal=d["physical_after"]-d["physical_before"],
             duplicate_fraction_of_allocated_before=round(d["duplicate_frame_bytes"]/d["physical_before"],4))
    rows.append(d)
assert sorted(d["workers"] for d in rows)==[1,8]
print(json.dumps(rows,indent=2,sort_keys=True))
