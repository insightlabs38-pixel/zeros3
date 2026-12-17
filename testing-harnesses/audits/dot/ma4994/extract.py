#!/usr/bin/env python3
import pathlib
import sys
src=pathlib.Path(sys.argv[1]).read_text()
def grab(start):
    i=src.index(start);j=src.index('\n}',i)
    return src[i:j+2]
orig=grab('func mergeSortedIDs(')
expect='out := make([]remoteProtID, 0, total)'
assert orig.count(expect)==1
variant=orig.replace('func mergeSortedIDs(runs [][]remoteProtID)', 'func mergeWithHintMA4994(runs [][]remoteProtID, hint bool)',1).replace(expect,'''reserve := total
 if hint { reserve = mergedReserveMA4994(runs,total) }
 out := make([]remoteProtID,0,reserve)''',1)
arms='''
func unionMA4994(runs [][]remoteProtID, mode int) []remoteProtID {
 if mode==0 || len(runs)<2 {return mergeSortedIDs(runs)}
 if mode==2 {return mergeWithHintMA4994(runs,true)}
 type shape struct {first,last [32]byte;n int}
 keys:=make(map[shape]int,len(runs))
 unique:=make([][]remoteProtID,0,len(runs))
 for _,r:=range runs{
  if len(r)==0 {continue}
  k:=shape{r[0].ID,r[len(r)-1].ID,len(r)}
  if prior,ok:=keys[k];ok{
   if slices.Equal(unique[prior],r){continue}
  }else{
   keys[k]=len(unique)
  }
  unique=append(unique,r)
 }
 if mode==1{return mergeSortedIDs(unique)}
 return mergeWithHintMA4994(unique,true)
}

func mergedReserveMA4994(runs [][]remoteProtID,total int) int {
 if total<4096{return total}
 anchor:=0
 for i,r:=range runs {if len(r)>len(runs[anchor]){anchor=i}}
 a:=runs[anchor]
 reserve:=len(a)
 for i,r:=range runs{
  if i==anchor || len(r)==0 {continue}
  n:=min(len(r),16)
  uncovered:=0
  for j:=range n{
   k:=r[j*len(r)/n]
   if _,ok:=slices.BinarySearchFunc(a,k,cmpProtID);!ok{uncovered++}
  }
  // Bias to reserve a little more. The hint cannot drop a row.
  q:=min(n,uncovered+1)
  reserve+=len(r)/n*q+(len(r)%n*q+n-1)/n
 }
 return min(total,reserve)
}
'''
pathlib.Path(sys.argv[2]).write_text('\n'.join(['package main\nimport("bytes";"slices")',
 grab('type remoteProtID struct {'),
 'func cmpProtID(a,b remoteProtID) int {return bytes.Compare(a.ID[:],b.ID[:])}',
 orig,variant,arms]))
