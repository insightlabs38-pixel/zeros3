"""Summarize the native receipt without conflating payload with allocation."""
from pathlib import Path
import json,re,sys
p=Path(sys.argv[1])
names=("workers","roots","units","maxgroup","duplicate_frame_bytes",
       "unit_encoded_bytes","logical_before","logical_after","physical_before","physical_after")
labels=re.compile(r"LR905 exact "+r" ".join(re.escape(k)+r"=(\d+)" for k in names)+r"$")
rows=[]
physical={}
post=re.compile(r"LR905 physical workers=(\d+) sealed_authenticated_units=(\d+) sealed_encoded_bytes=(\d+) record_index_bytes=(\d+) replay_candidates=(\d+)$")
for line in p.read_text().splitlines():
    f=post.search(line)
    if f:
        workers,units,encoded,frames,redo=map(int,f.groups())
        assert workers not in physical
        physical[workers]=(units,encoded,frames,redo)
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
assert sorted(d["workers"] for d in rows)==sorted(physical)==[1,8]
for row in rows:
    count,encoded,framing,redo=physical[row["workers"]]
    assert count==row["units"] and encoded==row["unit_encoded_bytes"] and redo==0
    row.update(sealed_record_index_bytes=framing, sealed_unit_payload_plus_framing=encoded+framing,
               sealed_unit_fraction_of_allocated_after=round((encoded+framing)/row["physical_after"],4))
print(json.dumps(rows,indent=2,sort_keys=True))
