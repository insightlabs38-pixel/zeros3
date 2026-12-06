#!/usr/bin/env python3
"""Extract both directly rewritten grouping algorithms into an isolated Go lab."""
from pathlib import Path
import sys
base,view,filt,split=map(lambda f:Path(f).read_text(),sys.argv[1:5])
def between(s,a,b,start=0):
    i=s.index(a,start); j=s.index(b,i)
    return s[i:j]
f=lambda s:between(s,"func planPackBatches(","\n// compactStore")
typ=between(base,"type compactCandidate struct {","\n// localityOrder")
old=f(base).replace("func planPackBatches","func planCopy",1)
view=f(view).replace("func planPackBatches","func planView",1)
split_new=between(split,"func splitColdCarry(","\nfunc (s *Store) carryLivePacksOnce(")
ctx=filt.index("func (s *Store) carryLivePacksOnce(")
new=between(filt,"\t\tmissing := 0","\n\t\tif enc.order",ctx)
new="\n".join(l for l in new.splitlines() if "need = append(need" not in l)
head='''package main
import "slices"
const packRecordHeaderSize = 44
type liveSet struct{marked map[[32]byte]bool}
func (l *liveSet) hasManifest(sum [32]byte)bool{return l.marked[sum]}
'''
helpers='''
func needCopy(req []compactCandidate,haveCopy []bool) []compactCandidate{
 var tneed []compactCandidate
 for i,c:=range req{if !haveCopy[i]{tneed=append(tneed,c)}}
 return tneed
}
func needSmart(req []compactCandidate,haveCopy []bool) []compactCandidate{
'''+new+'''
 return tneed
}
func splitCopy(rows []compactCandidate,l *liveSet)(data,meta []compactCandidate){
 for _,c:=range rows{if l.hasManifest(c.sum){meta=append(meta,c)}else{data=append(data,c)}}
 if len(meta)==0||len(data)==0{return rows,nil}
 return data,meta
}
'''
Path(sys.argv[5]).write_text(head+typ+old+"\n"+view+"\n"+split_new+"\n"+helpers)
