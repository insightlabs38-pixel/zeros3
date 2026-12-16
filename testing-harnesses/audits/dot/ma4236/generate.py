#!/usr/bin/env python3
"""Derive a single experimental sparse-index path from already qualified sampler."""
from pathlib import Path
import sys
source, output = map(Path,sys.argv[1:])
s=source.read_text()
def once(a,b):
    global s
    assert s.count(a)==1
    s=s.replace(a,b)
a=s.index("func (r *rawSampler) ma4198SavingOf(")
b=s.index("func repackRawSampleCoordinates",a)
base=s[a:b].replace("ma4198SavingOf","ma4236SavingOf",1)
needle="picks := repackRawSampleCoordinates(es, total, sealedPackKey(u.tier, u.ID))"
assert base.count(needle)==1
base=base.replace("var total int64","""if len(es)>65536 { return r.ma4198SavingOf(u,es,limit) }
    const stride=128
    var prefix [65536/stride]int64
    kept:=0
    var total int64""",1)
base=base.replace("total += int64(e.logical)","""total += int64(e.logical)
        kept++
        if kept%stride==0 { prefix[kept/stride-1]=total }""",1)
base=base.replace(needle,"""var picks [rawSampleStrata]int
    rng:=rand.New(rand.NewPCG(sealedPackKey(u.tier,u.ID),uint64(total)))
    for i,k:=range rawSampleOrder {
        lo,hi:=int64(k)*total/rawSampleStrata,(int64(k)+1)*total/rawSampleStrata
        at:=lo+rng.Int64N(max(1,hi-lo))
        block,_:=slices.BinarySearch(prefix[:kept/stride],at+1)
        var pos int64
        if block>0 { pos=prefix[block-1] }
        start:=block*stride
        for j:=start; j<min(start+stride,len(es));j++ {
            pos+=int64(es[j].logical)
            if at<pos { picks[i]=j; break }
        }
    }""")
once("func repackRawSampleCoordinates",base+"func repackRawSampleCoordinates")
output.write_text(s)
