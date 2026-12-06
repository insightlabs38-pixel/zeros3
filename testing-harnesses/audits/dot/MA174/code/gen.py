#!/usr/bin/env python3
"""Reduce the already-optional MA173 encoder's private anchor index."""
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
experiment=len(sys.argv)>2 and sys.argv[2]=='experiment'
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
old='func priceDeltaResidual173(candidates []deltaSketch173, target []byte, incumbent int) []byte {'
new='func priceDeltaResidual173(candidates []deltaSketch173, target []byte, incumbent int, recycle *[]uint64, sample int) []byte {'
if experiment:
 new='var testDeltaMode174 uint8\n\n'+new
edit(old,new)
a='blob, refs, e := xdEncode([]xdSrc{candidates[k].src}, target, 128<<10)'
b='''src:=candidates[k].src
 p:=dwDcoreDefaultParams()
 p.MinSampleBits=sample
 idx,e:=dwDcoreBuildIndexInto([][]byte{src.data},p,recycle)
 if e!=nil{return nil}
 ops:=idx.Match(target)
 if recycle!=nil{*recycle=idx.table}
 blob,refs,e:=xdEncodeOps([]xdSrc{src},xdFromDw(ops),target,128<<10)'''
if experiment:
 b=b.replace(' p.MinSampleBits=sample',''' p.MinSampleBits=sample
 if testDeltaMode174==0{recycle=nil}
 if testDeltaMode174<=1{p.MinSampleBits=0}else if testDeltaMode174==2{p.MinSampleBits=3}''')
edit(a,b)
edit('var sketch173 []deltaSketch173','var sketch173 []deltaSketch173\n var recycle174 []uint64\n sample174:=0\n if bp.uniqueBytes>=512<<10{sample174=3}')
edit('priceDeltaResidual173(sketch173, data, len(payload))','priceDeltaResidual173(sketch173, data, len(payload), &recycle174, sample174)')
sys.stdout.write(s)
