#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
import json,sys
from footer import parse,Refusal

root,trace=map(Path,sys.argv[1:3])
tracks=defaultdict(list)
for row in map(json.loads,trace.read_text().splitlines()):
    tracks[row["variant"]].extend(map(tuple,row["leaf"]))
for key,expected in sorted(tracks.items()):
    x=parse(root/f"{key}.vortex")
    witness=set(expected)
    seg=set(x["segments"])
    assert len(expected)==len(witness)==128
    assert witness<=seg,(key,len(witness-seg))
    print(json.dumps(dict(variant=key,exact_observed_matches=len(witness),registered_segments=len(x["segments"]),
       observed_wire_bytes=sum(b-a for a,b in witness),locator_read_bytes=x["read_bytes"],
       file_bytes=x["file_bytes"],other_segments=len(seg-witness))))
for p in sys.argv[3:]:
    x=parse(p)
    print(json.dumps(dict(additional=Path(p).name,registered_segments=len(x["segments"]),
        locator_read_bytes=x['read_bytes'],file_bytes=x['file_bytes'])))
