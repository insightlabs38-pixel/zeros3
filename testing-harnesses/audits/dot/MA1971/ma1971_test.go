package main

import (
 "encoding/binary"
 "slices"
 "testing"
)
func TestMA1971RetainedBundlePlanOwnership(t *testing.T){
 for _,tc:=range []struct{capacity,n int; clone bool}{
  {(1<<16)-1,100,false},{1<<16,1,true},{1<<16,1<<14,true},{1<<16,(1<<14)+1,false},{1<<17,1<<17,false},
 }{
  plan:=make([]bundleChunkDesc,tc.n,tc.capacity)
  for i:=range plan{
   binary.BigEndian.PutUint32(plan[i].sha[:4],uint32(i))
   plan[i].length=uint32(i%131+1)
  }
  exact:=slices.Clone(plan)
  owned:=ownedBundleSnapshotPlan(plan)
  if !slices.Equal(owned,exact){t.Fatal("owned plan changed wire order or length",tc)}
  if (&owned[0]!=&plan[0])!=tc.clone{t.Fatal("unexpected backing lifetime decision",tc)}
  if tc.clone&&cap(owned)!=len(owned){t.Fatal("old occurrence capacity retained",tc)}
 }
}
