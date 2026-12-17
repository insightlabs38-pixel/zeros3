#!/usr/bin/env python3
import pathlib
import sys
p,out=map(pathlib.Path,sys.argv[1:]);s=p.read_text()
old='p.ids[k] = mergeSortedIDs(b.runs[k])'
assert s.count(old)==1
s=s.replace(old,'p.ids[k] = mergeSortedIDs(coalesceProtectedRuns(b.runs[k]))')
idx=s.index('// mergeSortedIDs is')
helper='''// coalesceProtectedRuns only collapses exact duplicate checked rows. It
// does not compare root metadata or avoid fetching and validating any root.
// Cap pair testing, and allocate a replacement row of run headers only
// after establishing an exact duplicate.
func coalesceProtectedRuns(runs [][]remoteProtID) [][]remoteProtID {
 if len(runs)<4 || len(runs)>32 {return runs}
 var duplicate uint32
 for i,r:=range runs {
  if len(r)<8{continue}
  for j,prior:=range runs[:i] {
   if duplicate&(1<<j)!=0 || len(prior)!=len(r) ||
      prior[0].ID!=r[0].ID || prior[len(r)-1].ID!=r[len(r)-1].ID {
    continue
   }
   if slices.Equal(prior,r) {duplicate|=1<<i;break}
  }
 }
 if duplicate==0{return runs}
 keep:=make([][]remoteProtID,0,len(runs))
 for i,r:=range runs{
  if duplicate&(1<<i)==0{keep=append(keep,r)}
 }
 return keep
}

'''
out.write_text(s[:idx]+helper+s[idx:])
