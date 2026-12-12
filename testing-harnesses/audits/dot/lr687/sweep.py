#!/usr/bin/env python3
"""Crossing frequency of authority relocation batches, LR686 controls."""
import argparse, csv, pathlib, sys

root=pathlib.Path(__file__).resolve().parents[1]
sys.path.insert(0,str(root/"lr685"))
from replay import Segment, corpus, trace

def count(events,target):
    active=Segment()
    sealed=[]
    loc={}
    latest={}
    copy_batches=split_batches=0
    maxcopy=copy_total=maxframes=0
    def put(j):
        nonlocal active
        if active.frames and active.data+events[j][1]>target:
            active.sealed=True
            sealed.append(active)
            active=Segment()
        active.put(j,events[j][1])
        loc[j]=active
    for i,(k,b) in enumerate(events):
        if k in latest:
            prev=latest[k]
            loc[prev].live-=events[prev][1]
        latest[k]=i
        put(i)
        if (i+1)%512 and i+1!=len(events): continue
        if active.data>64*1024 and 4*active.live<3*(active.data-16):
            active.sealed=True
            sealed.append(active)
            active=Segment()
        victims=[g for g in sealed if 4*g.live<3*(g.data-16)]
        remove={id(g) for g in victims}
        frames=[j for g in victims for j in g.frames if latest[events[j][0]]==j]
        if frames:
            copy_batches+=1
            data=sum(events[j][1] for j in frames)
            if active.data+data>target:split_batches+=1
            copy_total+=data
            maxcopy=max(maxcopy,data)
            maxframes=max(maxframes,len(frames))
        for j in frames: put(j)
        sealed=[g for g in sealed if id(g) not in remove]
    return copy_batches,split_batches,maxcopy,copy_total,maxframes

if __name__=="__main__":
    p=argparse.ArgumentParser()
    p.add_argument("corpus",type=pathlib.Path)
    c=p.parse_args().corpus
    w=csv.writer(sys.stdout)
    w.writerow(("family","workload","target","nonempty_batches","batches_crossing_segment","max_copied_frame_bytes_in_batch","copied_bytes","max_copied_frames_in_batch"))
    for fam in ("curl","nginx","zstd"):
        rows=corpus(c,fam)
        for shape in ("stable","drift","uniform"):
            events=list(trace(rows,shape))
            for target in (64<<10,256<<10,1<<20):
                w.writerow((fam,shape,target,*count(events,target)))
