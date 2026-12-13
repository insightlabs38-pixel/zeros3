#!/usr/bin/env python3
"""Quantify scan-window bytes, not latency or I/O device traffic."""
import importlib.util
from pathlib import Path
import argparse, itertools, json, struct

sp=importlib.util.spec_from_file_location("seal_format",Path(__file__).resolve().parents[1]/"lr812"/"measure_seals.py")
seal=importlib.util.module_from_spec(sp)
sp.loader.exec_module(seal)


def read_frames(directory):
    lengths=[]
    for f in sorted(Path(directory).glob("*.zrg")):
        d=f.read_bytes()
        assert d[:4]==b"ZRG1"
        end=(struct.unpack_from("<Q",d,len(d)-seal.TR)[0] if d[-4:]==b"ZRGE" else len(d))
        offset=seal.HDR
        while offset<end:
            k,_,n=seal.frame(d,offset)
            assert k in (1,2)
            lengths.append(n);offset+=n
        assert offset==end
    assert lengths
    return lengths


def simulate(lengths,target,start_fraction,batch):
    # Controlled extrapolation using real record shapes. End before the active
    # group's seal so conclusions apply only to the growth-triggered read.
    frames=itertools.cycle(lengths)
    hot, ends=seal.HDR, []
    previous=hot
    for n in frames:
        if hot+n>target:break
        hot+=n
        if hot <= start_fraction*target:
            previous=hot
        else:
            ends.append(hot)
    if not ends: return None
    stock=new=0
    initial=previous
    event_indices=list(range(batch-1,len(ends),batch))
    if not event_indices or event_indices[-1]!=len(ends)-1:
        event_indices.append(len(ends)-1)
    for i in event_indices:
        end=ends[i]
        stock+=end
        new+=end-previous
        previous=end
    assert new==ends[-1]-initial
    return dict(stock=stock,suffix=new,horizon_frames=len(ends),refreshes=len(event_indices),initial_offset=initial)


if __name__=="__main__":
    p=argparse.ArgumentParser()
    p.add_argument("sources",nargs="+",metavar="LABEL=DIR")
    a=p.parse_args()
    out={}
    for source in a.sources:
        k,v=source.split("=",1)
        lengths=read_frames(v)
        runs={}
        for size in (16384,65536,1048576):
            for start in (0.0,0.5,0.9):
                for batch in (1,16,128,1024):
                    r=simulate(lengths,size,start,batch)
                    if r:runs[f"{size}/{start}/{batch}"]=r
        out[k]=dict(frames=len(lengths),frame_min=min(lengths),frame_max=max(lengths),lanes=runs)
    print(json.dumps(out,indent=2,sort_keys=True))
