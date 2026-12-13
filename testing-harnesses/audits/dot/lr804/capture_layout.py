#!/usr/bin/env python3
"""Materialize the preselected equal-budget comparisons; no parameter search."""
import json
from pathlib import Path
import struct
import sys
sys.path.insert(0, str(Path(__file__).resolve().parent.parent/"lr802"))
from placement import experiment, read_history, scenarios, MIB

cases=[("curl","true"),("libarchive","false"),("libarchive","tree")]
refs=Path("lr803/tmp")
out=[]
for family,mode in cases:
    files=[refs/f"{family}-{i}-{mode}-stored.refs" for i in range(6)]
    sizes, versions=read_history(files)
    keys=list(dict.fromkeys(sha.hex() for f in files for sha,n in struct.iter_unpack("<32sI",f.read_bytes())))
    assert len(keys)==len(sizes)
    pinned=dict(scenarios(versions))["pinned"]
    for policy,streams in [("fifo",1),("fixed",2)]:
        capture={}
        row=experiment(sizes,pinned,4*MIB,4*MIB,4*MIB,policy,streams,80,capture)
        assert capture["versions"]==[0,4,5] and len(capture["packs"])==row[-1]
        packs=[[keys[k] for k in a] for a in capture["packs"]]
        assert sum(80+sum(sizes[k] for k in a) for a in capture["packs"])==row[3]
        out.append({"family":family,"mode":mode,"policy":policy,"expected":row[3],
                    "rewrites":row[1],"pack_touches":row[7],"packs":packs,"versions":capture["versions"]})
print(json.dumps(out,separators=(",",":")))
