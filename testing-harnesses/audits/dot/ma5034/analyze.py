#!/usr/bin/env python3
"""Join the exact pre-existing and crossed cohort cells; never infer missing runs."""
import argparse
import json
from pathlib import Path
import re

p=argparse.ArgumentParser()
p.add_argument("--root",default=".")
a=p.parse_args()
root=Path(a.root)
def logs(stage):
    d=root/stage
    assert (d/"run.exit").read_text().strip()=="0"
    patterns=[]
    for lane in ("focus","race"):
        text=(d/"raw"/f"owner-{lane}.log").read_text()
        assert re.search(r"(?m)^PASS$",text)
        assert not re.search(r"(?m)^--- (?:SKIP|FAIL):",text)
        key=stage.upper()
        items=[line.split(key+" ",1)[1] for line in text.splitlines() if (" "+key+" ") in line]
        assert items
        patterns.append(items)
    assert patterns[0]==patterns[1],stage
    return patterns[0]
def named(rows,key):
    return [int(m) for row in rows for m in re.findall(r"(?:^|\s)"+re.escape(key)+r"=(\d+)",row)]
def crossed(lines):
    table={}
    k=None
    for line in lines:
        if line.startswith("arm="):
            k=line.split()[0].removeprefix("arm=")
            assert k not in table
            table[k]=[]
        else:
            assert k is not None
            table[k].append(line)
    return table
existing={
 "interleaved-count":named(logs("ma5018"),"original_objects_deleted"),
 "clustered-bytes":named(logs("ma5028"),"original_objects_deleted"),
}
assert existing=={"interleaved-count":[0],"clustered-bytes":[1,2]}
cells=crossed(logs("ma5034"))
assert set(cells)=={"interleaved-bytes","clustered-count"}
details={}
for k,rows in cells.items():
    released=named(rows,"original_objects_deleted")
    footprint=named(rows,"actual_provider_bytes")
    assert len(released)==2 and released[1]==2 and len(footprint)==1
    details[k]={"first_epoch_removed":released[0],"second_epoch_cumulative_removed":released[1],
                "replacement_provider_bytes":footprint[0]}
early={k:v[0] for k,v in existing.items()}
early.update({k:v["first_epoch_removed"] for k,v in details.items()})
print(json.dumps({"first_epoch_removed":early,"new_arms_only":details,
 "layout_effect_same_direction_under_both_caps":
   early["clustered-count"]>early["interleaved-count"] and early["clustered-bytes"]>early["interleaved-bytes"]},
 sort_keys=True,indent=2))
