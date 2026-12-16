"""Upper-bound head-table occupancy for complete validated short Zstd replays."""
from array import array
import collections
import hashlib
import json
from pathlib import Path
import subprocess

root=Path(__file__).resolve().parent.parent
fixture=root/"ma4144"
panels=json.loads((fixture/"fixture.json").read_text())["rows"]
assert len(panels)==10
rows=[]
for p in panels:
    if p["arm"] not in ("tiny","short","multi"):
        continue
    raw=(fixture/"fixture"/p["file"]).read_bytes()
    assert hashlib.sha256(raw).hexdigest()==p["file_sha"]
    data=subprocess.run(["zstd","-q","-d","-c"],input=raw,capture_output=True,check=True).stdout
    assert len(data)==p["plain_bytes"] and hashlib.sha256(data).hexdigest()==p["plain_sha"]
    # Computed over every possible frame position, not only actually indexed
    # positions. Preserve all 22 original hash bits; never squeeze into a
    # smaller hash value where the match chain would change.
    hb=22
    mask=(1<<32)-1
    keys=[(((a|b<<8|c<<16|d<<24)*2654435761)&mask)>>(32-hb)
          for a,b,c,d in zip(data,data[1:],data[2:],data[3:])]
    freq=collections.Counter(keys)
    upper=len(data)-3
    assert sum(freq.values())==upper
    slots=1<<(2*upper-1).bit_length()
    assert slots>=2*len(freq)
    codes=array("I",[0])*slots
    head=array("I",[0])*slots
    assert codes.itemsize==4 and head.itemsize==4
    oracle={}
    probes=collections.Counter()
    for pos,key in enumerate(keys,1):
        k=(key*2654435761)&(slots-1)
        steps=1
        while head[k] and codes[k]!=key:
            steps+=1
            k=(k+1)&(slots-1)
        assert head[k]==oracle.get(key,0)
        codes[k]=key
        head[k]=pos
        oracle[key]=pos
        probes[steps]+=1
    assert len(oracle)==len(freq)
    # The prototype would size by proven total positions; no histogram pass.
    dense_bytes=(1<<hb)*4
    hold=slots*8
    rows.append(dict(file=p["file"],positions=upper,full_hash_codes=1<<hb,distinct_upper=len(freq),
                     max_chain_upper=max(freq.values()),baseline_head_bytes=dense_bytes,
                     exact_key_probe_table_capacity=slots,exact_key_probe_table_bytes=hold,
                     input_updates_equivalent=sum(probes.values()),probing_past_first=upper-probes[1],
                     max_probes=max(probes)))
assert len(rows)==6
print(json.dumps(rows,indent=2))
