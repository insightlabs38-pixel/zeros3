package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "slices"
 "testing"
)
func TestMA1970ExactBundleSortAndGuards(t *testing.T){
 for _,n:=range []int{0,1,31,1<<14,1<<16,1<<18}{
  d:=make([]bundleChunkDesc,n)
  for i:=range d{
   var payload [8]byte
   k:=i%max(1,n*3/4)
   binary.LittleEndian.PutUint64(payload[:],uint64(k))
   d[i]=bundleChunkDesc{sha:sha256.Sum256(payload[:]),length:uint32(k%153+1)}
  }
  cmp:=func(a,b bundleChunkDesc)int{return bytes.Compare(a.sha[:],b.sha[:])}
  sorted:=slices.Clone(d);slices.SortFunc(sorted,cmp)
  reverse:=slices.Clone(sorted);slices.Reverse(reverse)
  if !likelyOrderedBundleChunkDigests(sorted)||!likelyOrderedBundleChunkDigests(reverse){t.Fatal("monotone guard failed",n)}
  if n>=1<<14&&likelyOrderedBundleChunkDigests(d){t.Fatal("random fixture not partitioned",n)}
  expect:=slices.CompactFunc(slices.Clone(sorted),func(x,y bundleChunkDesc)bool{return x.sha==y.sha})
  for _,input:=range [][]bundleChunkDesc{d,sorted,reverse}{
   actual,e:=planBundleChunks(input)
   if e!=nil||!slices.Equal(actual,expect){t.Fatalf("digest set or ordered length differed: %d %v",n,e)}
  }
 }
}
